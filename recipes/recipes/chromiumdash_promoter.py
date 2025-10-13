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

GAE_LUCI = "https://chrome-internal.googlesource.com/infradata/gae"
CHROMIUMDASH_REPO = "https://chrome-internal.googlesource.com/infra/infra_internal.git"
cc_list = ["chrome-release-infra+reviews@google.com"]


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
              }
                  """
    response_data = base64.b64encode(contents.encode('utf-8')).decode('ascii')
    return api.json.test_api.output({
        'value': response_data,
    })

  gae_checkout_dir = api.path.tmp_base_dir / 'gae_luci'
  try:
    shutil.rmtree(str(gae_checkout_dir))
  except FileNotFoundError as e:
    pass

  with api.step.nest("Check the need of deployment") as presentation:
    contents = api.gitiles.download_file(
        GAE_LUCI,
        'apps/chromiumdash/channels.json',
        branch="main",
        step_name='Download channels.json file',
        step_test_data=step_test_data)

    deployed_commit = json.loads(contents)["tarballs"][
        "infra_internal/chromiumdash"]["stable"].split("-")[1]
    presentation.logs['prod_deployed_version'] = deployed_commit
    tot_commit = api.gitiles.log(
        CHROMIUMDASH_REPO, "main",
        step_name="Fetch ChromiumDash ToT commit")[0][0]["commit"][:7]
    commits_since_deployment = api.gitiles.log(
        CHROMIUMDASH_REPO,
        ref=f"{deployed_commit}..{tot_commit}/appengine/chromiumdash",
        step_name='Fetch ChromiumDash commits since deployment')[0]

  if len(commits_since_deployment) > 0:
    api.git.checkout(url=GAE_LUCI, dir_path=gae_checkout_dir, submodules=False)
    authors = set(
        [commit['author']['email'] for commit in commits_since_deployment])
    cmd = [
        "./scripts/promote.py", "chromiumdash", "--canary", "--stable",
        "--commit"
    ]

    with api.context(cwd=gae_checkout_dir):
      api.step(
          "Run promotion script",
          cmd,
          stdout=api.raw_io.output_text(add_output_log=True),
      )
      cc_list.extend(authors)
      upload_cmd = [
          "git", "cl", "upload", f"--cc={','.join(cc_list)}", "--send-mail"
      ]
      api.step(
          "Upload CL",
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
      'Nothing to deploy',
      api.step_data(
          'Check the need of deployment.Fetch ChromiumDash ToT commit',
          api.json.output(
              {'log': [{
                  'commit': 'abcdef1234567890abcdef1234567890abcdef12'
              }]})),
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment',
          api.json.output({'log': []})),
      api.post_process(post_process.MustRun, "Nothing to deploy"),
      api.post_check(post_process.StatusSuccess),
      api.post_process(post_process.DropExpectation),
  )

  yield api.test(
      'Something to deploy',
      api.step_data(
          'Check the need of deployment.Fetch ChromiumDash ToT commit',
          api.json.output(
              {'log': [{
                  'commit': 'abcdef1234567890abcdef1234567890abcdef12'
              }]})),
      api.step_data(
          'Check the need of deployment.' \
          'Fetch ChromiumDash commits since deployment',
          api.json.output({
              'log': [{
                  "commit": "ad863be6d9d80696b172002cab74c6f1f56870b8",
                  "author": {
                      "email": "example1@google.com"
                  }
              }, {
                  "commit": "ad863be6d9d80696b172002cab74c6f1f56870b8",
                  "author": {
                      "email": "example2@google.com"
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
          "Upload CL",
          [
              '--cc=chrome-release-infra+reviews@google.com,'\
              'example1@google.com,example2@google.com'
          ],
      ),
      api.post_process(post_process.DoesNotRun, "Nothing to deploy"),
      api.post_process(post_process.DropExpectation),
  )
