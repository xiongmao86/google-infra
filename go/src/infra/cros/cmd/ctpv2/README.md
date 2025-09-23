# Build and run unit tests

```shell
cd ~/infra && \
eval `infra/go/env.py` && \
( cd infra/go/src/infra && \
  go fmt go.chromium.org/infra/cros/cmd/ctpv2/... go.chromium.org/infra/cros/cmd/cros_test_runner/... go.chromium.org/infra/cros/cmd/common_lib/... && \
  golangci-lint run --fix cros/cmd/ctpv2/... cros/cmd/cros_test_runner/... cros/cmd/common_lib/... && \
  go test go.chromium.org/infra/cros/cmd/ctpv2/... go.chromium.org/infra/cros/cmd/cros_test_runner/... go.chromium.org/infra/cros/cmd/common_lib/... && \
  go install go.chromium.org/infra/cros/cmd/ctpv2)
```

# Upload to CIPD

Build the binary (above), then run these commands to upload to CIPD:

```shell
cipd create -pkg-def infra/build/packages/ctpv2.yaml -ref $USER-test -pkg-var exe_suffix: -log-level=debug
```

Or if you don't have write access, then edit the ctpv2.yaml to write to experimental instead, and then give the bot read access.

```shell
cipd acl-edit 'experimental/chromiumos/infra/ctpv2' -reader user:chromeos-test-infra-prod@chromeos-bot.iam.gserviceaccount.com
```

## Run test with custom binary

Find a job similar to what you want to run, and download the request file.

```shell
led get-build 8705799697582966017 >~/job.json
```

Find "$chromeos/ctpv2" in job.json and edit the `cipd_label` to your $USER-test,
and if you changed the package name, edit `cipd_package` also. For example

```json
"$chromeos/ctpv2": {
  "version": {
    "cipd_label": "joebob-test",
    "cipd_package": "experimental/chromiumos/infra/ctpv2/${platform}"
  }
}
```

Then run the job

```shell
( cd ~/chromiumos/infra/recipes ; \
  cat ~/job.json | led edit-recipe-bundle | led launch )
```

# Finding logs in LUCI

* ensure ctpv2|ensure_installed -> stdout: Contains the CIPD hash of the ctpv2 binary
* ctpv2 sub-build (async) -> stdout: Logs from before containers are started
* ctpv2 sub-build (async)|Ctr service start|CrosToolRunner: Start cros-tool-runner server -> CTR Stdout: Has container start logs including hashes.
* 
