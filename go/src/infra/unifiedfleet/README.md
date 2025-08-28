# UFS developer guide

*This document is intended to be a reference for any developers looking to
modify or add functionality to UFS. It provides necessary details for most of
the use cases that we expect. Please contact <chrome-fleet-automation@google.com>
for any questions with regards to UFS*

[TOC]

[go/ufs-dev](http://go/ufs-dev)

## Testing UFS service locally

Run UFS locally on your workstation (provided you have permissions). Makefile
has a few builds that help you with this.

<<<<<<< PATCH SET (942494d5512a19d24bb844a879723ede29c64ced UFS: Add workflow for testing UFS with a local DataStore emu)
### Connecting to the Dev Datastore

To run UFS with a coneectioon to [the dev UFS datastore](https://pantheon.corp.google.com/datastore/databases?referrer=search&hl=en&project=unified-fleet-system-dev), run the following command:

||||||| BASE      (48d0fa1304465bd451eeba8a6dd78683b7f86670 Cleanup paths in instructions)
=======
>>>>>>> BASE      (718de340b2940a7c73d57e2d18c213f91065ad37 Roll recipe dependencies (trivial).)
```sh
make dev
```

<<<<<<< PATCH SET (942494d5512a19d24bb844a879723ede29c64ced UFS: Add workflow for testing UFS with a local DataStore emu)
### Connecting to a Local Datastore Emulator

To connect to a local datastore emulator, run the following command:

```sh
make dev-local-db
```

This will start a local datastore emulator and a UFS instance that is configured to connect to it.

#### Pre-requisites

The local Datastore emulator requires a Java 8+ JRE to be installed and on your system `PATH`.

**Mac OS:**

```sh
brew install openjdk@11
export PATH="/opt/homebrew/opt/openjdk@11/bin:$PATH"
```

#### Populating the Local Datastore with Production Data

To populate the local datastore with data from the production environment, follow these steps:

1. **Export the production Datastore data to a GCS bucket:**

    ```sh
    gcloud datastore export --project="unified-fleet-system" gs://unified-fleet-system-backup/$(date +%Y%m%d_%H%M%S)
    ```

2. **Download the snapshot to your local machine:**

    ```sh
    mkdir /tmp/ufs_snapshot
    gsutil -m cp -r gs://unified-fleet-system-backup/<SNAPSHOT_NAME> /tmp/ufs_snapshot
    ```

3. **Import the data into the local Datastore emulator:**

    ```sh
    curl -X POST localhost:8081/v1/projects/test-project:import \
    -H 'Content-Type: application/json' \
    -d '{"input_url":"/tmp/ufs_snapshot/<SNAPSHOT_NAME>/<SNAPSHOT_NAME>.overall_export_metadata"}'
    ```

### Authentication

||||||| BASE      (48d0fa1304465bd451eeba8a6dd78683b7f86670 Cleanup paths in instructions)
=======
>>>>>>> BASE      (718de340b2940a7c73d57e2d18c213f91065ad37 Roll recipe dependencies (trivial).)
You might need to run

```sh
luci-auth login -scopes "https://www.googleapis.com/auth/cloud-platform https://www.googleapis.com/auth/userinfo.email"
```

to setup local auth for the service.

You might need to run

```sh
gcloud auth application-default login
```

for PubSub permissions.

### Local API testing

You can make calls to your local version of the UFS service using `prpc` command line tool.

```sh
prpc call  -metadata "namespace:os" localhost:8800 unifiedfleet.api.v1.rpc.Fleet.GetMachineLSE <<EOF
{"name": "machineLSEs/<dut_name>"}
EOF
```

## Debugging UFS service using VSCode

If you're using VSCode, you can attach to your locally running service through
the debug menu. When prompted, find the `ufs-service` process and debug through
VSCode as usual. If you get an error, try following the prompt to modify your
[Yama](https://chromium.googlesource.com/chromium/src/+/HEAD/docs/linux/debugging.md#Allowing-attaching-to-foreign-processes)
settings and try again.

## Testing dumper service locally

The UFS dumper is a job that syncs the UFS DataStore data into BigQuery for use for analysis.

Run dumper locally on your workstation.

```sh
make dev-dumper
```

You might need to run

```sh
gcloud auth application-default login
```

for BigQuery permissions.

## Running cron jobs locally

shivas can be used to trigger the cron jobs locally. The makefile in shivas
source creates a local version `dev-shivas`. This can be used to trigger cron on
the local instance of `dumper`.

```sh
dev-shivas admin cron <cron-job-name>
```

## Adding a new field

Adding a new field to a proto includes some subtleties and may involve changes
outside this directory.

### Logging

Proto entity updates are logged at the controller layer in
[change.go](app/controller/change.go). Make sure any new fields get added there.

### BigQuery

If the proto is used in BigQuery, the BigQuery table schemas should be updated
once after the proto is merged to dev and once after a UFS push to prod. To do
so, run the [setup\_bigquery.sh](api/v1/models/bigquery/setup_bigquery.sh)
script.

In addition, any PLX scripts that require this field should get updated within
[google3](http://google3/configs/monitoring/chromeos_infra_monitoring/lab_platform/plx/).

### shivas

If the field needs shivas support, update the appropriate files in the shivas
repo. Notably, this may require UFS changes that aren't directly used by the
service, such as [app/util/input.go](app/util/input.go)

### ChromeOS Swarming for DUTs

ChromeOS Swarming fetches DUT info via a shivas command.

If the new field **is not** used to schedule tests,
[shivas](../cmd/shivas/internal/ufs/cmds/bot/internal-print-bot-info.go) should
be updated to expose the relevant field.

If the new field is used to schedule tests, shivas does not need any updates.
Instead, the skylab swarming library will need to be updated in two areas:

* [SchedulableLabels proto](../libs/skylab/inventory/device.proto)
* [A new converter/reverter for SchedulableLabels <-> swarming dimensions](../libs/skylab/inventory/swarming/)

In addition, another UFS util file,
[app/util/osutil/exporting\_adapter.go](app/util/osutil/exporting_adapter.go),
will need to include the new field when constructing a SchedulableLabels struct
for the corresponding entity.

Any skylab proto changes will require regeneration of code via `go generate`
within both the skylab library and UFS directories.
