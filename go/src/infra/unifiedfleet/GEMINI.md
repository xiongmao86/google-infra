# Unified Fleet System (UFS) Developer Guide

This document provides a guide for developers working with the Unified Fleet System (UFS).

## Debugging IP Allocation Issues

When debugging IP allocation issues, the following files are a good starting point:

* `app/util/network.go`: This file contains the core logic for parsing VLANs, allocating IPs, and handling CIDR blocks.
* `app/controller/vlan.go`: This file contains the controller logic for managing VLANs.
* `app/util/network_test.go`: This file contains the unit tests for the IP allocation logic.

### The `maxPreallocatedVlanSize` Constant

The `maxPreallocatedVlanSize` constant in `app/util/network.go` defines the maximum number of IP addresses that can be pre-allocated for a VLAN. If you're working with large CIDR blocks (e.g., `/18`), you may need to increase this value to avoid IP allocation errors.

## Manual Testing

For instructions on how to test UFS manually with the `shivas` command-line tool, see the `GEMINI.md` file in the `shivas` directory.
