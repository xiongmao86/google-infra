# Shivas Developer Guide

This document provides a guide for developers working with the `shivas` command-line tool.

## Common Commands

`shivas` is used to interact with the Unified Fleet System (UFS). It provides a variety of commands for managing resources, including:

* `add`: Create new resources (e.g., `vlan`, `rack`, `machine`, `nic`, `host`).
* `get`: Retrieve information about existing resources.
* `update`: Modify existing resources.
* `delete`: Remove resources.

For detailed usage of each command, run `shivas [command] [subcommand] -help`.

## Manual Testing with a Local UFS Instance

When you've made changes to the UFS service, it's a good practice to test them manually using `shivas` against a local UFS instance. This ensures that your changes are working as expected before you deploy them.

Here's a step-by-step guide for testing a complex scenario, such as adding a new host with all its dependencies:

### 1. Start the Local UFS Service

Navigate to the `unifiedfleet` directory and start the local UFS service:

```bash
cd ../../infra/unifiedfleet
make dev
```

You may need to authenticate with `luci-auth login` if you haven't already.

### 2. Build the `shivas` Tool

Navigate to the `shivas` directory and build the tool:

```bash
cd ../../infra/cmd/shivas
make
```

### 3. Run `shivas` Commands

Now you can use the `shivas` tool to interact with your local UFS instance. Remember to use the `-local` flag to target the local server.

Here's an example of how to create a new host and all its dependencies:

**a. Create a Rack**

```bash
SHIVAS_NAMESPACE=browser ./shivas add rack -name test-rack -zone atl97 -local
```

**b. Create a Machine**

```bash
SHIVAS_NAMESPACE=browser ./shivas add machine -name test-machine -rack test-rack -zone atl97 -local
```

**c. Create a NIC**

```bash
SHIVAS_NAMESPACE=browser ./shivas add nic -name test-nic -machine test-machine -mac 00:00:00:00:00:01 -local
```

**d. Create a VLAN**

```bash
SHIVAS_NAMESPACE=browser ./shivas add vlan -name browser:999 -cidr-block 10.10.0.0/18 -zone atl97 -local
```

**e. Create a Host**

```bash
SHIVAS_NAMESPACE=browser ./shivas add host -name test-host -vlan browser:999 -ip 10.10.50.50 -machine test-machine -prototype browser:vm -vm-capacity 1 -nic test-nic -local
```

### 4. Clean Up Test Data

After you've verified your changes, it's a good practice to clean up the test data you've created.

```bash
SHIVAS_NAMESPACE=browser ./shivas delete host test-host -local
SHIVAS_NAMESPACE=browser ./shivas delete nic test-nic -local
SHIVAS_NAMESPACE=browser ./shivas delete machine test-machine -local
SHIVAS_NAMESPACE=browser ./shivas delete rack test-rack -local
SHIVAS_NAMESPACE=browser ./shivas delete vlan browser:999 -local
```

### 5. Running Tests

To run the tests, use the `make test` command from within the `shivas` directory.
This will run all the unit tests in the `shivas` directory and its subdirectories.
