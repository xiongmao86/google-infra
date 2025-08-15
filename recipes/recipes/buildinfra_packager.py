# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to perform packaging for build repo."""

import re
import textwrap

from recipe_engine.post_process import (DoesNotRun, MustRun, StatusSuccess,
                                        StatusFailure, StepEnvContains,
                                        StepCommandContains, StepCommandRE,
                                        DropExpectation)

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'recipe_engine/buildbucket',
    'recipe_engine/cipd',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/golang',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/raw_io',
    'recipe_engine/resultdb',
    'recipe_engine/runtime',
    'recipe_engine/step',
]

GO_VERSION_RE = re.compile(r'^go (\d+\.\d+(?:\.\d+)?)$', re.MULTILINE)

CIPD_PACKAGES = {
    'siso': {
        'platforms': {
            'linux-386': {
                'GOOS': 'linux',
                'GOARCH': '386',
                'GO386': 'sse2',
            },
            'linux-amd64': {
                'GOOS': 'linux',
                'GOARCH': 'amd64',
                'GOAMD64': 'v1',
            },
            'linux-arm64': {
                'GOOS': 'linux',
                'GOARCH': 'arm64'
            },
            'linux-armv6l': {
                'GOOS': 'linux',
                'GOARCH': 'arm64',
                'GOARM': '6',
            },
            'linux-loong64': {
                'GOOS': 'linux',
                'GOARCH': 'loong64',
            },
            'mac-amd64': {
                'GOOS': 'darwin',
                'GOARCH': 'amd64',
                'GOAMD64': 'v1',
            },
            'mac-arm64': {
                'GOOS': 'darwin',
                'GOARCH': 'arm64',
            },
            'windows-386': {
                'GOOS': 'windows',
                'GOARCH': '386',
                'GO386': 'sse2',
            },
            'windows-amd64': {
                'GOOS': 'windows',
                'GOARCH': 'amd64',
                'GOAMD64': 'v1',
            },
            'windows-arm64': {
                'GOOS': 'windows',
                'GOARCH': 'arm64',
            },
        },
    }
}


def RunSteps(api):
  c = api.gclient.make_config()
  soln = c.solutions.add()
  repo_name = 'build'
  soln.name = repo_name
  soln.url = 'https://chromium.googlesource.com/build.git'
  soln.revision = 'HEAD'
  api.gclient.c = c

  checkout_dir = api.path.cache_dir / 'builder'
  with api.context(cwd=checkout_dir):
    bot_update_step = api.bot_update.ensure_checkout()

  source_dir = checkout_dir / repo_name

  # CIPD package tags.
  if api.buildbucket.build.number <= 0:
    raise ValueError('buildnumbers must be enabled')
  tags = {
      # Follow infra/infra CIPD tagging conventions.
      'luci_build':
          '%s/%s/%s' %
          (api.buildbucket.build.builder.bucket,
           api.buildbucket.build.builder.builder, api.buildbucket.build.number),
      'git_repository':
          soln.url.removesuffix('.git'),
      # Like infra/infra use this instead of api.buildbucket.gitiles_commit.id
      # because it will be blank when the build was triggered manually.
      'git_revision':
          bot_update_step.properties['got_revision'],
  }

  # Run for each package.
  for module_name, package_config in CIPD_PACKAGES.items():
    module_dir = source_dir / module_name

    with api.step.nest('package %s' % module_name):
      # Detect Go version for this module.
      mod_text = api.file.read_text('read go.mod', module_dir / 'go.mod')
      match = GO_VERSION_RE.search(mod_text)
      if not match:
        raise api.step.StepFailure('Did not detect Go version for %s' %
                                   module_name)
      go_version = match.group(1)

      # Use api.buildenv convention for go install path.
      # https://source.chromium.org/chromium/infra/infra_superproject/+/main:infra/recipes/recipe_modules/buildenv/api.py;l=45;drc=30da3ade8ba5ac29f692188148c2b684ceef1c02
      go_path = api.path.cache_dir / ('go%s' % go_version.replace('.', '_'))

      # Use detected Go version to work with this module.
      with api.golang(
          version=go_version, path=go_path), api.context(
              cwd=source_dir / module_dir,
              # We do not use cgo in the build repo.
              env={'CGO_ENABLED': '0'}):
        for platform, env in package_config['platforms'].items():
          binary_name = (
              '%s.exe' %
              module_name) if env['GOOS'] == 'windows' else module_name
          build_dir = api.path.mkdtemp()
          with api.step.nest('platform %s' % platform), api.context(env=env):
            # Ensure we have permissions to upload before continuing.
            package_name = 'build/%s/%s' % (module_name, platform)
            api.cipd.acl_check(
                package_name, reader=True, writer=True, owner=False)

            # Build the binary to be packaged.
            api.step(
                'go build',
                [
                    'go',
                    'build',
                    '-v',
                    '-o',
                    build_dir / binary_name,
                    # https://crrev.com/c/2780212
                    '-trimpath',
                    '-ldflags=-buildid=',
                    # https://crrev.com/c/3964679
                    '-buildvcs=false',
                ])

            # CIPD build.
            package_out = api.path.mkstemp()
            pkg = api.cipd.PackageDefinition(package_name, build_dir)
            pkg.add_file(build_dir / binary_name)
            pkg.add_version_file('.versions/%s.cipd_version' % binary_name)
            api.cipd.build_from_pkg(pkg, package_out)

            # CIPD upload. Skip if experimental.
            if (api.runtime.is_experimental or
                api.buildbucket.builder_name.endswith('-exp')):
              api.step.empty(
                  'no CIPD package upload in experimental mode',
                  log_text=api.json.dumps({
                      'package_name': package_name,
                      'package_out': package_out,
                      'refs': ['latest'],
                      'tags': tags,
                  }))
            else:
              api.cipd.register(
                  package_name, package_out, refs=['latest'], tags=tags)


def GenTests(api):
  yield api.test(
      'basic_linux',
      api.buildbucket.ci_build(
          project='infra-internal',
          bucket='prod',
          builder='buildinfra-packager',
          git_repo='https://chromium.googlesource.com/build',
          build_id=8707963641443097697,
          build_number=123),
      api.platform('linux', 64),
      api.step_data(
          'bot_update',
          api.bot_update.output_json(
              first_sln='build',
              revision_mapping={'got_revision': 'build'},
              fixed_revisions={'build': 'a' * 40})),
      api.step_data(
          'package siso.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/siso
              go 1.23.4
              '''))),
      api.post_process(
          StepCommandContains, 'package siso.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.23.4']),

      # Check linux-amd64.
      api.post_process(
          MustRun,
          'package siso.platform linux-amd64.acl-check build/siso/linux-amd64'),
      api.post_process(
          StepCommandRE,
          'package siso.platform linux-amd64.go build',
          [
              'go', 'build', '-v', '-o', '.*/siso', '-trimpath',
              '-ldflags=-buildid=', '-buildvcs=false'
          ],
      ),
      api.post_process(StepEnvContains,
                       'package siso.platform linux-amd64.go build', {
                           'GOOS': 'linux',
                           'GOARCH': 'amd64',
                           'GOAMD64': 'v1'
                       }),
      api.post_process(
          StepCommandContains,
          'package siso.platform linux-amd64.build build/siso/linux-amd64', [
              'cipd', 'pkg-build', '-pkg-def',
              api.json.dumps({
                  'data': [{
                      'file': 'siso'
                  }, {
                      'version_file': '.versions/siso.cipd_version'
                  }],
                  'install_mode': '',
                  'package': 'build/siso/linux-amd64',
                  'root': '[CLEANUP]/tmp_tmp_3'
              })
          ]),
      api.post_process(
          StepCommandRE,
          'package siso.platform linux-amd64.register build/siso/linux-amd64', [
              'cipd', 'pkg-register', '.*', '-ref', 'latest', '-tag',
              'git_repository:https://chromium.googlesource.com/build', '-tag',
              'git_revision:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '-tag',
              'luci_build:prod/buildinfra-packager/123', '-metadata',
              'build_id:8707963641443097697', '-json-output',
              '/path/to/tmp/json'
          ]),

      # Check windows-amd64.
      api.post_process(MustRun, ('package siso.platform windows-amd64.'
                                 'acl-check build/siso/windows-amd64')),
      api.post_process(
          StepCommandRE,
          'package siso.platform windows-amd64.go build',
          [
              'go', 'build', '-v', '-o', '.*/siso\.exe', '-trimpath',
              '-ldflags=-buildid=', '-buildvcs=false'
          ],
      ),
      api.post_process(StepEnvContains,
                       'package siso.platform windows-amd64.go build', {
                           'GOOS': 'windows',
                           'GOARCH': 'amd64',
                           'GOAMD64': 'v1'
                       }),
      api.post_process(
          StepCommandContains,
          'package siso.platform windows-amd64.build build/siso/windows-amd64',
          [
              'cipd', 'pkg-build', '-pkg-def',
              api.json.dumps({
                  'data': [{
                      'file': 'siso.exe'
                  }, {
                      'version_file': '.versions/siso.exe.cipd_version'
                  }],
                  'install_mode': '',
                  'package': 'build/siso/windows-amd64',
                  'root': '[CLEANUP]/tmp_tmp_17'
              })
          ]),
      api.post_process(
          StepCommandRE, ('package siso.platform windows-amd64.'
                          'register build/siso/windows-amd64'),
          [
              'cipd', 'pkg-register', '.*', '-ref', 'latest', '-tag',
              'git_repository:https://chromium.googlesource.com/build', '-tag',
              'git_revision:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '-tag',
              'luci_build:prod/buildinfra-packager/123', '-metadata',
              'build_id:8707963641443097697', '-json-output',
              '/path/to/tmp/json'
          ]),

      # Check mac-arm64.
      api.post_process(
          MustRun,
          'package siso.platform mac-arm64.acl-check build/siso/mac-arm64'),
      api.post_process(
          StepCommandRE,
          'package siso.platform mac-arm64.go build',
          [
              'go', 'build', '-v', '-o', '.*/siso', '-trimpath',
              '-ldflags=-buildid=', '-buildvcs=false'
          ],
      ),
      api.post_process(StepEnvContains,
                       'package siso.platform mac-arm64.go build', {
                           'GOOS': 'darwin',
                           'GOARCH': 'arm64'
                       }),
      api.post_process(
          StepCommandContains,
          'package siso.platform mac-arm64.build build/siso/mac-arm64', [
              'cipd', 'pkg-build', '-pkg-def',
              api.json.dumps({
                  'data': [{
                      'file': 'siso'
                  }, {
                      'version_file': '.versions/siso.cipd_version'
                  }],
                  'install_mode': '',
                  'package': 'build/siso/mac-arm64',
                  'root': '[CLEANUP]/tmp_tmp_13'
              })
          ]),
      api.post_process(
          StepCommandRE,
          'package siso.platform mac-arm64.register build/siso/mac-arm64', [
              'cipd', 'pkg-register', '.*', '-ref', 'latest', '-tag',
              'git_repository:https://chromium.googlesource.com/build', '-tag',
              'git_revision:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '-tag',
              'luci_build:prod/buildinfra-packager/123', '-metadata',
              'build_id:8707963641443097697', '-json-output',
              '/path/to/tmp/json'
          ]),

      # Check linux-armv6l.
      api.post_process(
          MustRun,
          'package siso.platform linux-armv6l.acl-check build/siso/linux-armv6l'
      ),
      api.post_process(
          StepCommandRE,
          'package siso.platform linux-armv6l.go build',
          [
              'go', 'build', '-v', '-o', '.*/siso', '-trimpath',
              '-ldflags=-buildid=', '-buildvcs=false'
          ],
      ),
      api.post_process(StepEnvContains,
                       'package siso.platform linux-armv6l.go build', {
                           'GOOS': 'linux',
                           'GOARCH': 'arm64',
                           'GOARM': '6'
                       }),
      api.post_process(
          StepCommandContains,
          'package siso.platform linux-armv6l.build build/siso/linux-armv6l', [
              'cipd', 'pkg-build', '-pkg-def',
              api.json.dumps({
                  'data': [{
                      'file': 'siso'
                  }, {
                      'version_file': '.versions/siso.cipd_version'
                  }],
                  'install_mode': '',
                  'package': 'build/siso/linux-armv6l',
                  'root': '[CLEANUP]/tmp_tmp_7'
              })
          ]),
      api.post_process(
          StepCommandRE,
          'package siso.platform linux-armv6l.register build/siso/linux-armv6l',
          [
              'cipd', 'pkg-register', '.*', '-ref', 'latest', '-tag',
              'git_repository:https://chromium.googlesource.com/build', '-tag',
              'git_revision:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', '-tag',
              'luci_build:prod/buildinfra-packager/123', '-metadata',
              'build_id:8707963641443097697', '-json-output',
              '/path/to/tmp/json'
          ]),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'experimental',
      api.buildbucket.ci_build(
          project='infra-internal',
          bucket='prod',
          builder='buildinfra-packager-exp',
          git_repo='https://chromium.googlesource.com/build',
          build_number=123),
      api.platform('linux', 64),
      api.step_data(
          'bot_update',
          api.bot_update.output_json(
              first_sln='build',
              revision_mapping={'got_revision': 'build'},
              fixed_revisions={'build': 'a' * 40})),
      api.step_data(
          'package siso.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/siso
              go 1.23.4
              '''))),
      api.post_process(
          StepCommandContains, 'package siso.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.23.4']),

      # Check linux-amd64.
      api.post_process(
          StepCommandContains,
          'package siso.platform linux-amd64.build build/siso/linux-amd64',
          ['cipd', 'pkg-build', '-pkg-def']),
      api.post_process(
          DoesNotRun,
          'package siso.platform linux-amd64.register build/siso/windows-amd64'
      ),
      api.post_process(MustRun,
                       ('package siso.platform linux-amd64.'
                        'no CIPD package upload in experimental mode')),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'missing_buildnumber',
      api.buildbucket.ci_build(
          project='infra-internal',
          bucket='prod',
          builder='buildinfra-packager',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('linux', 64),
      api.expect_exception('ValueError'),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'bad_module',
      api.buildbucket.ci_build(
          project='infra-internal',
          bucket='prod',
          builder='buildinfra-packager',
          git_repo='https://chromium.googlesource.com/build',
          build_number=123),
      api.platform('linux', 64),
      api.step_data(
          'package siso.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/siso
              go 1.2badversion
              '''))),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      api.expect_status('FAILURE'),
  )
