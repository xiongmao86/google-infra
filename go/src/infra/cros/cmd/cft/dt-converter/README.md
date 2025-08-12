# dt-converter

A command-line tool for data conversion.

## Description

The `dt-converter` tool is a command-line utility that facilitates data conversion to required formats. It supports specifying units, LSNexuses, and modes for the conversion process.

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
dt-converter convert -unit <unit1> [-mh] [-tf] -labservice <labservice_address> [-lsnexus <lsnexus1>]
```

**Example:**

```bash
dt-converter run -unit unit1 -unit unit2 -tf -mh -labservice localhost:123 -lsnexus lsnexus1 -lsnexus lsnexus2
```
