# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to run ci/try for build repo.

This refers to https://chromium.googlesource.com/build,
and is not to be confused with other repositories such as
https://chromium.googlesource.com/chromium/tools/build.
(See recipe_simulation.py for that repository)
"""

import re
import textwrap

from recipe_engine.post_process import (DoesNotRun, MustRun, StatusSuccess,
                                        StatusFailure, StepCommandContains,
                                        StepCommandRE, DropExpectation)

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'recipe_engine/buildbucket',
    'recipe_engine/cipd',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/golang',
    'recipe_engine/raw_io',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/resultdb',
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
    api.bot_update.ensure_checkout()

  source_dir = checkout_dir / repo_name
  go_mod_files = api.file.glob_paths(
      'find go.mod files',
      source_dir,
      '*/go.mod',
  )
  if not go_mod_files:
    raise api.step.StepFailure('No go.mod files found in the repository.')

  # TODO(b/434584529): Don't rely on hardcoded tag?
  version = 'prod'
  if not api.platform.is_linux:
    version = 'git_revision:5fb3ca203842fd691cab615453f8e5a14302a1d8'
  adapter = api.cipd.ensure_tool('infra/tools/result_adapter/${platform}',
                                 version)

  for mod_file in go_mod_files:
    module_dir = api.path.dirname(mod_file)
    dirname = api.path.basename(module_dir)

    # Detect Go version for this module.
    with api.step.nest('go module %s' % dirname):
      mod_text = api.file.read_text('read go.mod', mod_file)
      match = GO_VERSION_RE.search(mod_text)
      if not match:
        raise api.step.StepFailure('Did not detect Go version for %s' % dirname)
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
        # Only proceed if packages are found for this platform.
        if not api.step(
            'go list', ['go', 'list', '-json', './...'],
            stdout=api.raw_io.output_text()).stdout.strip():
          api.step.empty('skipping as no packages found on this platform')
          continue

        # Build and test for the current platform.
        api.step('go build', ['go', 'build', './...'])
        api.step(
            'go test',
            api.resultdb.wrap(
                [
                    adapter, 'go', '--', 'go', 'test', '-shuffle=on',
                    '-fullpath', '-json', './...'
                ],
                module_name='build > //%s:go_tests' % dirname,
                module_scheme='go',
                base_variant={'platform': api.platform.name},
                include=True,
            ))

        # If we'll package this module for CIPD, then try and cross-compile it
        # for all supported platforms.
        if dirname in CIPD_PACKAGES:
          package_config = CIPD_PACKAGES[dirname]
          for platform, env in package_config['platforms'].items():
            with api.context(env=env):
              api.step('go build (%s)' % platform, ['go', 'build', './...'])


def GenTests(api):

  def CheckGoDir(check, step_odict, module_name):
    step = step_odict['go module %s.go build' % module_name]
    check(step.cwd == api.path.cache_dir / 'builder' / 'build' / module_name)
    step = step_odict['go module %s.go test' % module_name]
    check(step.cwd == api.path.cache_dir / 'builder' / 'build' / module_name)

  yield api.test(
      'basic_no_cipd',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('linux', 64),
      api.step_data('find go.mod files',
                    api.file.glob_paths([
                        'foo/go.mod',
                        'bar/go.mod',
                    ])),
      api.post_process(
          StepCommandContains,
          'install infra/tools/result_adapter.ensure_installed',
          ['-ensure-file', 'infra/tools/result_adapter/${platform} prod']),
      api.step_data(
          'go module foo.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/foo
              go 1.23.4'''))),
      api.post_process(
          StepCommandContains, 'go module foo.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.23.4']),
      api.override_step_data(
          'go module foo.go list',
          stdout=api.raw_io.output_text("""{
                                        "Name": "main",
                                        }
                                        {
                                        "Name": "subpkg",
                                        }""")),
      api.post_process(StepCommandContains, 'go module foo.go test', [
          'rdb', 'stream', '-module-name', 'build > //foo:go_tests',
          '-module-scheme', 'go', '-var', 'platform:linux', '-new', '-realm',
          'infra:try', '-include', '--',
          '[START_DIR]/cipd_tool/infra/tools/result_adapter/'
          '6754af9632a2745e85c293e5aac0863370d9bd3330b9938c00cadfd215227d77/'
          'result_adapter', 'go', '--', 'go', 'test', '-shuffle=on',
          '-fullpath', '-json', './...'
      ]),
      api.post_process(CheckGoDir, 'foo'),
      api.step_data(
          'go module bar.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/bar
              go 1.24'''))),
      api.post_process(
          StepCommandContains, 'go module bar.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.24']),
      api.override_step_data(
          'go module bar.go list',
          stdout=api.raw_io.output_text("""{
                                        "Name": "main",
                                        }
                                        {
                                        "Name": "subpkg",
                                        }""")),
      api.post_process(StepCommandContains, 'go module bar.go test', [
          'rdb', 'stream', '-module-name', 'build > //bar:go_tests',
          '-module-scheme', 'go', '-var', 'platform:linux', '-new', '-realm',
          'infra:try', '-include', '--',
          '[START_DIR]/cipd_tool/infra/tools/result_adapter/'
          '6754af9632a2745e85c293e5aac0863370d9bd3330b9938c00cadfd215227d77/'
          'result_adapter', 'go', '--', 'go', 'test', '-shuffle=on',
          '-fullpath', '-json', './...'
      ]),
      api.post_process(CheckGoDir, 'bar'),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'with_cipd',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('linux', 64),
      api.step_data('find go.mod files', api.file.glob_paths(['siso/go.mod'])),
      api.post_process(
          StepCommandContains,
          'install infra/tools/result_adapter.ensure_installed',
          ['-ensure-file', 'infra/tools/result_adapter/${platform} prod']),
      api.step_data(
          'go module siso.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/siso
              go 1.23.4'''))),
      api.post_process(
          StepCommandContains, 'go module siso.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.23.4']),
      api.override_step_data(
          'go module siso.go list',
          stdout=api.raw_io.output_text("""{
                                        "Name": "main",
                                        }
                                        {
                                        "Name": "subpkg",
                                        }""")),
      api.post_process(StepCommandContains, 'go module siso.go test', [
          'rdb', 'stream', '-module-name', 'build > //siso:go_tests',
          '-module-scheme', 'go', '-var', 'platform:linux', '-new', '-realm',
          'infra:try', '-include', '--',
          '[START_DIR]/cipd_tool/infra/tools/result_adapter/'
          '6754af9632a2745e85c293e5aac0863370d9bd3330b9938c00cadfd215227d77/'
          'result_adapter', 'go', '--', 'go', 'test', '-shuffle=on',
          '-fullpath', '-json', './...'
      ]),
      api.post_process(MustRun, 'go module siso.go build (linux-386)'),
      api.post_process(CheckGoDir, 'siso'),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'skip_other_platform',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('linux', 64),
      api.step_data('find go.mod files',
                    api.file.glob_paths(['other_platform/go.mod'])),
      api.post_process(
          StepCommandContains,
          'install infra/tools/result_adapter.ensure_installed',
          ['-ensure-file', 'infra/tools/result_adapter/${platform} prod']),
      api.step_data(
          'go module other_platform.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/other_platform
              go 1.24.1'''))),
      api.post_process(
          StepCommandContains, 'go module other_platform.ensure_installed',
          ['-ensure-file', 'infra/3pp/tools/go/${platform} version:3@1.24.1']),
      api.override_step_data(
          'go module other_platform.go list',
          stdout=api.raw_io.output_text('')),
      api.post_process(DoesNotRun, 'go module other_platform.go build',
                       'go module other_platform.go test'),
      api.post_process(MustRun,
                       ('go module other_platform.'
                        'skipping as no packages found on this platform')),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  # TODO(b/434584529): Should be unnecessary if result_adapter version can be
  # platform-independent.
  yield api.test(
      'version_win',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('win', 64),
      api.step_data('find go.mod files', api.file.glob_paths(['foo/go.mod'])),
      api.post_process(StepCommandRE,
                       'install infra/tools/result_adapter.ensure_installed', [
                           'cipd.bat',
                           'ensure',
                           '-root',
                           '.*',
                           '-ensure-file',
                           re.escape('infra/tools/result_adapter/${platform}') +
                           ' git_revision:.*',
                           '-max-threads',
                           '0',
                           '-json-output',
                           '.*',
                       ]),
      api.step_data(
          'go module foo.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/foo
              go 1.23.4'''))),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  # TODO(b/434584529): Should be unnecessary if result_adapter version can be
  # platform-independent.
  yield api.test(
      'version_mac',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.platform('mac', 64),
      api.step_data('find go.mod files', api.file.glob_paths(['foo/go.mod'])),
      api.post_process(StepCommandRE,
                       'install infra/tools/result_adapter.ensure_installed', [
                           'cipd',
                           'ensure',
                           '-root',
                           '.*',
                           '-ensure-file',
                           re.escape('infra/tools/result_adapter/${platform}') +
                           ' git_revision:.*',
                           '-max-threads',
                           '0',
                           '-json-output',
                           '.*',
                       ]),
      api.step_data(
          'go module foo.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/foo
              go 1.23.4'''))),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'bad_module',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.step_data('find go.mod files', api.file.glob_paths([
          'bad/go.mod',
      ])),
      api.step_data(
          'go module bad.read go.mod',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/bad
              go 1.2aaaaaaaaaa.3'''))),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      api.expect_status('FAILURE'),
  )

  yield api.test(
      'no_modules',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.step_data('find go.mod files', api.file.glob_paths([])),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      api.expect_status('FAILURE'),
  )
