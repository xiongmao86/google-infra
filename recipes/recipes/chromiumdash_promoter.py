# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import recipe_api
from recipe_engine import post_process
import json
import shutil
import base64

DEPS = [
    'depot_tools/git',
    'depot_tools/gitiles',
    'recipe_engine/context',
    'recipe_engine/json',
    'recipe_engine/path',
    'recipe_engine/raw_io',
    'recipe_engine/step',
]

GAE_REPO_URL = 'https://chrome-internal.googlesource.com/infradata/gae'
CHROMIUMDASH_REPO = 'https://chrome-internal.googlesource.com/infra/infra_internal.git'
DEFAULT_CC_LIST = ['chrome-release-infra+reviews@google.com']


def RunSteps(api):

  def step_test_data():
    contents = """{
                "canaryPercent": 20,
                "tarballs": {
                  "infra_internal/chromiumdash": {
                    "canary": "32441-1713c8a",
                    "stable": "32441-1713c8a",
                    "staging": "32441-1713c8a"
                  },
                  "luci-go/cookieserver": {
                    "canary": "18951-285f53d",
                    "stable": "18951-285f53d",
                    "staging": "18951-285f53d"
                  }
                }
              }"""
    response_data = base64.b64encode(contents.encode('utf-8')).decode('ascii')
    return api.json.test_api.output({
        'value': response_data,
    })

  gae_checkout_dir = api.path.cleanup_dir / 'gae_luci'

  with api.step.nest('Check the need of deployment') as presentation:
    contents = api.gitiles.download_file(
        GAE_REPO_URL,
        'apps/chromiumdash/channels.json',
        branch="main",
        step_name='Download channels.json file',
        step_test_data=step_test_data)

    parsed_channels = json.loads(contents)

    deployed_prod_commit = parsed_channels['tarballs'][
        'infra_internal/chromiumdash']['stable'].split('-')[1]
    presentation.logs['prod_deployed_version'] = deployed_prod_commit
    staging_commit = parsed_channels['tarballs']['infra_internal/chromiumdash'][
        'staging'].split('-')[1]
    presentation.logs['staging_deployed_version'] = staging_commit
    presentation.links['changes_between_staging_and_prod'] \
      = "https://chrome-internal.googlesource.com/infra/infra_internal.git" \
      "/+log/{deployed_prod_commit}..{staging_commit}/appengine/chromiumdash"
    page = 0
    commits_since_deployment = []
    # handle paging
    while True:
      cursor = None
      commits, cursor = api.gitiles.log(
          CHROMIUMDASH_REPO,
          ref=f'{deployed_prod_commit}..{staging_commit}\
            /appengine/chromiumdash',
          cursor=cursor,
          step_name=f'Fetch ChromiumDash commits since deployment-{page}')

      commits_since_deployment += commits

      if cursor is not None:
        page = page + 1
      else:
        break

  if len(commits_since_deployment) > 0:
    api.git.checkout(
        url=GAE_REPO_URL, dir_path=gae_checkout_dir, submodules=False)

    # using dict instead of set to preserve
    # the insertion order which is needed for tests
    authors = dict.fromkeys(
        [commit['author']['email'] for commit in commits_since_deployment])
    cmd = [
        './scripts/promote.py', 'chromiumdash', '--canary', '--stable',
        '--commit'
    ]

    with api.context(cwd=gae_checkout_dir):
      api.step(
          'Run promotion script',
          cmd,
          stdout=api.raw_io.output_text(add_output_log=True),
      )
      cc_list = DEFAULT_CC_LIST + list(authors)

      # TODO: b/451878525 - assign oncaller as reviewer
      upload_cmd = [
          'git', 'cl', 'upload', f'--cc={",".join(cc_list)}', '--send-mail'
      ]
      api.step(
          'Upload CL',
          upload_cmd,
          stdout=api.raw_io.output_text(add_output_log=True),
      )
  else:
    api.step.empty(
        'Nothing to deploy',
        status=api.step.SUCCESS,
        step_text='Nothing to deploy')


def GenTests(api):
  yield api.test(
      'nothing_to_deploy',
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment-0',
          api.json.output({'log': []})),
      api.post_process(post_process.MustRun, 'Nothing to deploy'),
      api.post_check(post_process.StatusSuccess),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'something_to_deploy',
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment-0',
          api.json.output({
              'log': [{
                  'commit': 'a1b2c3d4e5f67890abcdef1234567890abcdef12',
                  'author': {
                      'email': 'example1@google.com'
                  }
              }, {
                  'commit': '0987654321fedcba9876543210fedcba98765432',
                  'author': {
                      'email': 'example2@google.com'
                  }
              }, {
                  'commit': 'fedcba0123456789abcdef0123456789abcdef01',
                  'author': {
                      'email': 'example2@google.com'
                  }
              }],
              'next': '867677659e54935fa999f790ccfe3467cabb64a5'
          })),
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment-1',
          api.json.output({
              'log': [{
                  'commit': '867677659e54935fa999f790ccfe3467cabb64a5',
                  'author': {
                      'email': 'example1@google.com'
                  }
              }],
              'next': '867677659e54935fa999f790ccfe3467cabb64a5'
          })),
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment-2',
          api.json.output({
              'log': [{
                  'commit': '867677659e54935fa999f790ccfe3467cabb64a5',
                  'author': {
                      'email': 'example3@google.com'
                  }
              }]
          })),
      api.step_data(
          'Run promotion script',
          stdout=api.raw_io.output_text('Dummy output'),
          retcode=0),
      api.post_check(post_process.StatusSuccess),
      api.post_process(
          post_process.StepCommandContains,
          'Upload CL',
          [
              '--cc=chrome-release-infra+reviews@google.com,example1@google.com,example2@google.com,example3@google.com'
          ],
      ),
      api.post_process(post_process.DoesNotRun, 'Nothing to deploy'),
      api.post_process(post_process.DropExpectation),
  )
