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

### `run`

Executes the data conversion with the specified parameters.

**Usage:**

```bash
dt-converter run -unit <unit1> -mode <mode1> -labservice <labservice_address> [-lsnexus <lsnexus1>]
```

**Options:**

*   `-unit` (required): A list of unit names. Can be specified multiple times.
*   `-mode` (required): A list of conversion modes. Can be specified multiple times.
*   `-labservice` (required): The address of the labservice (e.g., localhost:123).
*   `-lsnexus` (optional): A list of LSNexus names. Can be specified multiple times.

**Example:**

```bash
dt-converter run -unit unit1 -unit unit2 -mode tf -mode mh -labservice localhost:123 -lsnexus lsnexus1 -lsnexus lsnexus2
```
