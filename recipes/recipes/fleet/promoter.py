# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""
A generic promoter for fleet services.

The recipe parse the channel.json to update the canary/prod docker image to the
same version w/ the staging.

It is configured by the following properties:
  - promoter_name: unique name of the promoter. E.g., "device-manager"
  - services: a json array of service names. E.g.,
    `["device-lease-service", "notifier-service"]`
  - image_name_template: the template for the gcr image name. E.g.,
    "gcr.io/chops-public-images-prod/device-manager/{service}"
  - channels_path_template: the template for the channels.json path. E.g.,
    "projects/device-manager/{service}/channels.json"
  - chromium_link_template: the template for the chromium link. E.g.,
    "https://chromium.googlesource.com/infra/infra/+log/{}..{}/go/src/infra/device_manager"
  - git_branch_name: the name for the git branch. E.g.,
    "fleet_device_manager_promoter"
  - commit_message_title: the title for the commit message. E.g.,
    "device-manager: push to prod"
"""

from PB.go.chromium.org.luci.buildbucket.proto import common as common_pb
from PB.recipe_engine import result as result_pb2
from recipe_engine import post_process
from recipe_engine.recipe_api import Property
from RECIPE_MODULES.infra.fleet import fleet_promoter

DEPS = [
    "depot_tools/bot_update",
    "depot_tools/gclient",
    "depot_tools/git",
    "depot_tools/git_cl",
    "recipe_engine/cipd",
    "recipe_engine/context",
    "recipe_engine/file",
    "recipe_engine/json",
    "recipe_engine/path",
    "recipe_engine/properties",
    "recipe_engine/step",
    "recipe_engine/url",
    "fleet",
]

PROPERTIES = {
    "promoter_name":
        Property(
            kind=str,
            help="Unique name of the promoter (e.g., 'device-manager')."),
    "services":
        Property(
            kind=list,
            help="List of service names to promote (e.g., "
            "['device-lease-service', 'notifier-service'])."),
    "image_name_template":
        Property(
            kind=str,
            help="Template for the GCR image name (e.g., "
            "'gcr.io/chops-public-images-prod/device-manager/{service}')."),
    "channels_path_template":
        Property(
            kind=str,
            help="Template for the channels.json file path (e.g., "
            "'projects/device-manager/{service}/channels.json')."),
    "chromium_link_template":
        Property(
            kind=str,
            help="Template for the Chromium Gitiles link for diffs (e.g., "
            "'https://chromium.googlesource.com/infra/infra/+log/{}..{}/go/src/infra/device_manager')."
        ),
    "git_branch_name":
        Property(
            kind=str,
            help="Name for the local Git branch to be created (e.g., "
            "'fleet_device_manager_promoter')."),
    "commit_message_title":
        Property(
            kind=str,
            help="Title for the Git commit message (e.g., "
            "'device-manager: push to prod')."),
}


def RunSteps(api, promoter_name, services, image_name_template,
             channels_path_template, chromium_link_template, git_branch_name,
             commit_message_title):

  class GenericPromoter(fleet_promoter.FleetPromoter):

    @classmethod
    def get_image_name(cls, service: str = None) -> str:
      return image_name_template.format(service=service)

    @classmethod
    def get_channels_path(cls, service: str = None) -> str:
      return channels_path_template.format(service=service)

    @classmethod
    def get_chromium_link(cls, *args) -> str:
      return chromium_link_template.format(*args)

  api.gclient.set_config("infradata_cloud_run")
  update_result = api.bot_update.ensure_checkout()
  source_dir = update_result.source_root.path

  packages_dir = api.path.cleanup_dir / "packages"
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package("infra/tools/luci/lucicfg/${platform}", "latest")
  api.cipd.ensure(packages_dir, ensure_file)

  with api.context(cwd=source_dir):
    with api.step.nest("create local branch"):
      api.git("branch", "-D", git_branch_name, ok_ret=(0, 1))
      api.git("checkout", "-t", "origin/main", "-b", git_branch_name)

    with api.step.nest("check/update channels json"):
      versions = {}
      for service in services:
        versions[service] = GenericPromoter.try_update_service(api, service)

      if all(v is None for v in versions.values()):
        api.step("Skip the push due to no changes", cmd=None)
        return result_pb2.RawResult(
            status=common_pb.SUCCESS,
            summary_markdown="push skipped due to no changes",
        )

    api.step("generate files", cmd=["lucicfg", "generate", "main.star"])

    with api.step.nest("upload CL") as upload_step:
      repo_url = api.git.config_get("remote.origin.pushurl")
      api.git("remote", "set-url", "origin", repo_url.decode("utf-8"))

      api.git("add", ".")
      desc = [commit_message_title, ""]
      for service in services:
        desc.append(
            GenericPromoter.gen_cl_description(api, service, versions[service]))
        desc.append("")
      api.git("commit", "-m", "\n".join(desc))
      api.git_cl.upload(
          "\n".join(desc),
          name="git cl upload",
          upload_args=[
              "--force",
              "--bypass-hooks",
              "--use-commit-queue",
              "--set-bot-commit",
          ],
      )
      step = api.git_cl(
          "issue",
          ["--json", api.json.output()],
          name="git cl issue",
          step_test_data=lambda: api.json.test_api.output({
              "issue": 123456789,
              "issue_url": "https://chromium-review.googlesource.com/c/1234567",
          }),
      )
      out = step.json.output
      step.presentation.links["Issue %s" % out["issue"]] = out["issue_url"]
      upload_step.links["Issue {}".format(out["issue"])] = out["issue_url"]

    api.step.empty(f"{promoter_name} push to prod: done")
    return result_pb2.RawResult(
        status=common_pb.SUCCESS,
        summary_markdown="\n".join(desc)[:4000],
    )


def GenTests(api):

  def gen_channels_json(service_name, image_name_template):
    return {
        "images": {
            image_name_template.format(service=service_name): {
                "canary": "1",
                "stable": "1",
                "staging": "1",
            }
        }
    }

  yield api.test(
      "foo-promoter",
      api.properties(
          promoter_name="foo-promoter",
          services=["foo-service", "bar-service"],
          image_name_template="gcr.io/chops-public-images-prod/foo/{service}",
          channels_path_template="projects/foo/{service}/channels.json",
          chromium_link_template="https://chromium.googlesource.com/infra/infra/+log/{}..{}/go/src/infra/foo",
          git_branch_name="fleet_foo_promoter",
          commit_message_title="foo: push to prod",
      ),
  )

  yield api.test(
      'no_update',
      api.properties(
          promoter_name="foo-promoter",
          services=["foo-service"],
          image_name_template="gcr.io/chops-public-images-prod/foo/{service}",
          channels_path_template="projects/foo/{service}/channels.json",
          chromium_link_template="https://chromium.googlesource.com/infra/infra/+log/{}..{}/go/src/infra/foo",
          git_branch_name="fleet_foo_promoter",
          commit_message_title="foo: push to prod",
      ),
      api.override_step_data(
          'check/update channels json.read channels json for service '
          'foo-service',
          api.file.read_json(
              gen_channels_json(
                  "foo-service",
                  "gcr.io/chops-public-images-prod/foo/{service}"))),
      api.post_process(post_process.SummaryMarkdown,
                       "push skipped due to no changes"),
      api.post_process(post_process.StatusSuccess),
      api.post_process(post_process.DoesNotRun, "upload CL"),
      api.post_process(post_process.DropExpectation),
  )
