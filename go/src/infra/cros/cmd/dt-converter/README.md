# dt-converter

A command-line tool to generate test configurations from DUT topology.

## Description

The `dt-converter` tool is a command-line utility that fetches DUT (Device Under Test) topology information from a labservice and converts it into configuration files for various testing frameworks.

It currently supports generating configurations for:

- Tradefed (`-tf` mode)
- Mobile Harness / Mobly (`-mh` mode)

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
dt-converter convert -unit <unit_name> -labservice <labservice_address> [-mh] [-tf] [-lsnexus <dut-name>=<lsnexus_address>]
```

**Flags:**

- `-unit`: (Required, repeatable) The name of the DUT or unit to look up.
- `-labservice`: (Required) The address of the labservice instance (e.g., `localhost:1485`).
- `-lsnexus`: (Optional, repeatable) Associates an LSNexus service with a specific DUT. The format is `<dut-name>=<lsnexus_address>`.
- `-tf`: (Optional) Enables Tradefed mode, which prints Tradefed command-line parameters to standard output.
- `-mh`: (Optional) Enables Mobile Harness mode, which generates a Mobly config file.
- `-logdir`: (Optional) Directory for storing logs and generated config files. Defaults to `logs`.
- `-config_name`: (Optional) The filename for the generated Mobly config. Defaults to `test_config.yml`.

**Example:**

```bash
dt-converter convert -unit chromeos8-row28-rack17-host6 -labservice localhost:1485 -tf -mh -lsnexus chromeos8-row28-rack17-host6=localhost:9100 -logdir /tmp -config_name=my.ha 2>/dev/null
```

Expected output like

```bash
-s chromeos8-row28-rack17-host6:5555
--invocation-data lsnexus_primary.host=localhost
--invocation-data lsnexus_primary.port=9100
--invocation-data servo.host=chromeos8-row28-rack17-labstation
--invocation-data servo.port=9906
-c /tmp/my.ha
```

And content of `/tmp/my.ha` is.

```yaml
TestBeds:
- Name: LocalTestBed
  TestParams:
    lsnexus_chromeos8-row28-rack17-host6: localhost:9100
    servod_chromeos8-row28-rack17-host6: chromeos8-row28-rack17-labstation:9906
  Controllers:
    OpenWrtDevice:
    - hostname: chromeos8-row28-rack17-host6-router
    - hostname: chromeos8-row28-rack17-host6-pcap
    AndroidDevice:
    - serial: chromeos8-row28-rack17-host6:5555
      role: source_device
    BtReferenceDevice:
    - hostname: chromeos8-row28-rack17-host6-btpeer1
      username: root
      password: test0000
    - hostname: chromeos8-row28-rack17-host6-btpeer2
      username: root
      password: test0000
    - hostname: chromeos8-row28-rack17-host6-btpeer3
      username: root
      password: test0000
    - hostname: chromeos8-row28-rack17-host6-btpeer4
      username: root
      password: test0000
```

## Push to prod

```bash
cipd set-ref chromiumos/infra/dt-converter/linux-amd64 -ref prod -version latest
```

## Test environment

The cli only depends to the labservice.

### Start local labservice

```bash
cd ~/cr/infra/go/src/infra/cros/cmd/labservice
go build && ./labservice  -addr 0.0.0.0:1485 -service-account-json ~/.ssh/service-account.json -ufs-service ufs.api.cr.dev
```
