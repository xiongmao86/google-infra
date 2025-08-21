# dt-converter

A command-line tool for data conversion.

## Description

The `dt-converter` tool is a command-line utility that facilitates data conversion between different formats. It supports specifying units, LSNexuses, and modes for the conversion process.

## Supported Commands

### `help`

Prints a list of supported commands and their descriptions.

**Usage:**

```bash
dt-converter help
```

### `convert`

Executes the data conversion with the specified parameters.

**Usage:**

```bash
dt-converter convert -unit <unit1> -labservice <labservice_address> [-mh -tf -lsnexus <lsnexus1>]
```

**Example:**

```bash
dt-converter convert -unit chromeos8-row28-rack17-host6 -labservice localhost:1485 -tf -mh -lsnexus localhost:9100 -logdir /tmp -config_name=my.ha 2>/dev/null
```

## Push to prod
```bash
$ cipd set-ref chromiumos/infra/dt-converter/linux-amd64 -ref prod -version latest
```

## Test environment

The cli only depends to the labservice.

### Start local labservice

```bash
$ cd ~/cr/infra/go/src/infra/cros/cmd/labservice
$ go build && ./labservice  -addr 0.0.0.0:1485 -service-account-json ~/.ssh/service-account.json -ufs-service ufs.api.cr.dev
```
