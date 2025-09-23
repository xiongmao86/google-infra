# Using firmware-filter

There are several flags that can be passed to the firmware-filter.

Arg                    | Description
---------------------- | -----------
`-ro SPEC,SPEC,...`    | Flash the RO and RW AP firmware from specified location.
`-rw SPEC,SPEC,...`    | Flash the RW AP firmware from specified location. This takes place after the RO flashing.
`-ec-ro SPEC,SPEC,...` | Flash the RO EC firmware from specified location. Defaults to the same as AP RO.
`-ec-rw SPEC,SPEC,...` | Flash the RW EC firmware from specified location. Defaults to the same as AP RW.
`-testarg key=SPEC`    | Resolve SPEC and populate test args with result. It will add a new arg or replace existing.
`-force`               | Force the firmware to be reinstalled, even if it is already the correct version.
`-fw-prov-tag=TAG`     | The tag to use for cros-fw-provision (defaults to prod_cros-fw-provision)

The SPEC arg can be one of the following:

SPEC                  | Description
--------------------- | -----------
`gs://tar.bz2` url    | Specify a specific url to a firmware_from_source.tar.bz2 archive.
`firmwareBoardBranch` | Find the latest branch build for the DUT's board.
`cros`                | Use the firmware_from_source.tar.bz2 from the OS build. NOTE: Many launched devices do not build firmware in the OS build.
`M-1`                 | The newest EC milestone branch. Normally one version below the Chrome OS version at ToT.
`M-2`                 | The 2nd newest EC milestone branch.
`M-n`                 | The nth newest EC milestone branch.
`12345.678.0`         | A specific version. Both the firmware branch builder, and the OS builders will be searched for the version.

Specifications can be comma separated

## In suite schedule

Add this to your `config_gen.create_config()` call in your star file.

```starlark
config_gen.create_config(
    ... # existing args
    karbon_filters = [
        config_gen.create_known_udf(
            "firmware-filter",
            args = [
                "-ro", "firmwareBoardBranch,cros",
                "-ec-ro", "M-1,firmwareBoardBranch,cros",
                "-ec-rw", "M-1,firmwareBoardBranch,cros",
            ],
        ),
    ],
    run_via_trv2 = True,
    dynamic_trv2 = True,
)
```

## From crosfleet

Here is an example of running the tast test `firmware.FwSplashScreen` on
`nissa/joxer` in pool `faft-test` with the latest firmware branch build flashed
to RO and RW.

```shell
crosfleet run test -trv2 -dynamic-trv2 -harness=tast \
  -board nissa -model joxer -pool faft-test \
  -user-defined-filter='{"containerInfo":{"binaryArgs":["-ro", "firmwareBoardBranch,cros", "-ec-ro", "M-1,firmwareBoardBranch,cros", "-ec-rw", "M-1,firmwareBoardBranch,cros"],"container": {"name":"firmware-filter"}}}' \
  -exit-early -dim label-servo_state:WORKING firmware.FwSplashScreen
```

# Bigquery Usage

This filter uses a
[materialized view](https://pantheon.corp.google.com/bigquery?ws=!1m7!1m6!12m5!1m3!1sfirmware-bigquery!2sus-central1!3s3bf00f55-aac6-40af-9b20-de1eeee9fad3!2e1)
in BigQuery to optimize the query time of finding the latest builds. It is
refreshed automatically every hour.

# Production deployment

1.  The code is built automatically by
    [infra-packager-linux-64](https://ci.chromium.org/ui/p/infra-internal/builders/prod/infra-packager-linux-64)
    and pushed to
    [CIPD](https://chrome-infra-packages.appspot.com/p/chromiumos/infra/ctpv2-filters/firmware-filter/linux-amd64).
    This builder is triggered after every commit.
2.  The CIPD package is tagged `staging` by
    [firmware-uprev-staging](https://luci-milo.appspot.com/ui/p/chromeos/builders/infra/firmware-uprev-staging)
    [once a day at 0:00 UTC](https://source.corp.google.com/h/chrome-internal/chromeos/superproject/+/main:infra/config/firmware_uprev/main.star).
    This same builder also builds the docker container at
    [us-docker.pkg.dev/cros-registry/test-services/firmware-filter](http://us-docker.pkg.dev/cros-registry/test-services/firmware-filter)
    and labels it `staging_firmware-filter`.
3.  The CIPD package & docker container is tagged `prod` by
    [firmware-uprev-prod](https://luci-milo.appspot.com/ui/p/chromeos/builders/infra/firmware-uprev-prod).
    This is started manually by running the command `bb add
    "chromeos/infra/firmware-uprev-prod"`.
4.  When a Ctpv2 test runs it picks the firmware-filter sha256 sum to use by
    reading from firestore. The docker labels are not used at all.

## Finding the current prod version

If you want to know, is my change in production yet? Look at
[CIPD](https://chrome-infra-packages.appspot.com/p/chromiumos/infra/ctpv2-filters/firmware-filter/linux-amd64),
and click on a instance. It will be tagged with all the commit ids that build
this instance. If one of those commit ids is equal to or later than your change,
then your change is included in that instance.

# Debugging

If you are looking at a
[failed test run](http://go/bbid/8741669481538299105/infra), and you want to see
the logs, find the section `ctpv2 sub-build (async)` -> `Suite Executions
(async)`, then open the logs under `Read Container Logs`, `Container Start:
firmware-filter`, and `Filter execution: firmware-filter`.

# Checkout the code

See
https://chromium.googlesource.com/infra/infra/+/main/doc/source.md#checkout-code

# Building

## firmware-filter binary

```shell
# If you fetched to somewhere other than ~/infra, change these paths.
cd ~/infra/infra && \
eval `go/env.py` && \
( cd go/src/infra && \
  go install go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter )
```

The binary will be installed into ~/infra/infra/go/bin

## Upload to CIPD

Build the binary (above), then run these commands to upload to CIPD:

```shell
cd ~/infra/infra && \
cipd create -pkg-def build/packages/firmware-filter.yaml -ref ${USER}-test -pkg-var exe_suffix: -verbose
```

## Uprev docker container

After you have uploaded to CIPD

```shell
cd ~/infra/infra && \
eval `go/env.py` && \
( cd go/src/infra && \
  go install go.chromium.org/infra/cros/cmd/container_uprev ) && \
container_uprev cli -label ${USER}-test -target firmware-filter
```

Be sure to note the digest printed by this command.

# Testing

## Lint and formatting

```
cd ~/infra/infra && \
eval `go/env.py` && \
( cd go/src/infra && \
  go fmt go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter && \
  golangci-lint run --fix cros/cmd/ctpv2-filters/firmware-filter/... )
```

## Unit tests

```shell
# If you fetched to somewhere other than ~/infra, change these paths.
cd ~/infra/infra && \
eval `go/env.py` && \
( cd go/src/infra && \
  go test go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter/... )
```

## Do all the things

```shell
cd ~/infra/infra && \
eval `go/env.py` && \
( cd go/src/infra && \
  go fmt go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter && \
  golangci-lint run --fix cros/cmd/ctpv2-filters/firmware-filter/... && \
  go test go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter/... && \
  go install go.chromium.org/infra/cros/cmd/ctpv2-filters/firmware-filter)
```

## Locally

1.  Get a request.json from a luci job such as
    https://logs.chromium.org/logs/chromeos/buildbucket/cr-buildbucket/8745841814552538721/+/u/ctpv2_sub-build__async_/u/step/39/log/1
    and save it to ~/request.json. From the command line use:

    ```shell
    curl -o ~/request.json -H "authorization: Bearer `luci-auth token`" '<url>'
    ```

2.  [Build and install](#firmware-filter-binary)

3.  Run

    ```shell
    firmware-filter server -serviceAccountCred ADC \
       -ro firmwareBoardBranch,cros \
       -ec-ro M-1,firmwareBoardBranch,cros \
       -ec-rw M-1,firmwareBoardBranch,cros
    ```

4.  In another window make an RPC call

    ```shell
    source ~/.cftmeta && \
    /google/bin/releases/cloud-commerce-producer/tools/textproto2json/json2textproto.par \
    --type_url=type.googleapis.com/chromiumos.test.api.InternalTestplan <~/request.json | \
    grpc_cli call localhost:$SERVICE_PORT chromiumos.test.api.GenericFilterService.Execute \
    --channel_creds_type=insecure --call_creds=none
    ```

## Using Crosfleet

This is an example of running the staging version of firmware-filter.

```
crosfleet run suite -trv2 -dynamic-trv2 -board skyrim -model frostflow \
-pool faft-test -user-defined-filter='{"containerInfo":{"binaryArgs":["-ro","15390.781.0","-ec-ro","16311.0.0"], "container": {"name":"firmware-filter", "tags": ["staging_firmware-filter"], "digest":"sha256:", "repository": { "hostname": "us-docker.pkg.dev", "project": "cros-registry/test-services" }}}}' \
-exit-early -test-name-includes tast.meta.RemotePass sample_suite
```

or to run the test version you generated above:

```
crosfleet run suite -trv2 -dynamic-trv2 -board skyrim -model frostflow \
-pool faft-test -user-defined-filter='{"containerInfo":{"binaryArgs":["-ro","15390.781.0","-ec-ro","16311.0.0"], "container": {"name":"firmware-filter", "tags": ["'${USER}'-test"], "digest":"sha256:", "repository": { "hostname": "us-docker.pkg.dev", "project": "cros-registry/test-services" }}}}' \
-exit-early -test-name-includes tast.meta.RemotePass sample_suite
```

## Using LED

This will launch a test job on buildbucket, but with a modified config of your
choosing.

1.  [Rebuild and push docker image](#uprev-docker-container)
2.  Pick an existing test run that is similar to what you want to run. Go to the
    ancestor build. Or you can start at go/kron- to find a test run. Example:
    http://go/bbid/8741669481538299105/infra
3.  `led get-build 8741669481538299105 >~/job.json`
4.  Edit job.json, and find all of the `firmware-filter` and add the digest
    printed by `docker push` above, and add the repository information.

    1.  If needed, also edit the `firmware-filter`'s `binaryArgs`.
    2.  Example

        ```json
        "container": {
          "name": "firmware-filter",
          "digest": "sha256:e525e3466a11325c265bad9f49cf607aa24147567d95803c4aa97337a0633d58",
          "repository": {
            "hostname": "us-docker.pkg.dev",
            "project": "cros-registry/test-services"
          }
        }
        ```

5.  Run job:

    ```shell
    cd ~/chromiumos/infra/recipes
    cat ~/job.json | led edit-recipe-bundle | led launch
    ```

## Reformat this file

```
mdformat --compatibility --in_place go/src/infra/cros/cmd/ctpv2-filters/firmware-filter/README.md
```
