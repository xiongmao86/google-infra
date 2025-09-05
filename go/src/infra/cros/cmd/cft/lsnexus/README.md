# lsnexus

A command-line tool used to start the LSNexus service, which is a prerequisite for managing Servod through the BOLS service.

## Description

The `lsnexus` CLI helps you manage communication with a labstation and Servod. It offers two operational modes to suit different needs:

- CFT mode: Automatically starts the service and controls it using Start and Stop RPCs on the GenericService.
- ATE mode: Starts the service, specifically configured with the -dut and -labservice parameters you provide.

Upon startup, the service will create a file named `lsnexus_port` in the specified log directory. This file contains the port number the service is listening on.

### Example

#### Start service like in CFT

```
server --port=12345 --logs=/tmp/
```

#### Start service with self initizlization

```bash
lsnexus server --port=12345 --logs=/tmp/ -labservice localhost:1485 -dut chromeos8-row14-rack8-host13
```

### Start local labservice

```bash
cd ~/cr/infra/go/src/infra/cros/cmd/labservice
go build
./labservice  -addr 0.0.0.0:1485 -service-account-json ~/.ssh/service-account.json -ufs-service ufs.api.cr.dev
```
