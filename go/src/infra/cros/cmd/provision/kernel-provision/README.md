# Kernel Provisioning Tool

This document describes the `kernel-provision` tool, a utility designed to
provision kernel prebuilts onto Android-based ChromeOS devices.

## Overview

The `kernel-provision` tool operates as a state machine that automates the
entire process of updating a device's kernel-related partitions. This includes
downloading necessary artifacts, preparing the device, flashing the new images,
updating and signing the required Android Verified Boot (AVB) metadata, and
cleaning up the device state.

## Usage

The tool is invoked with a JSON configuration file that specifies the kernel
prebuilts to install. For an example of the `install.json` file format, see the
[Foil Provision documentation](../foil-provision/README.md).

The protobuf definition for the installation configuration can be found at
`../../../../../go.chromium.org/chromiumos/config/proto/chromiumos/test/api/provision.proto`.

## Building

To build the `foil-provision` tool, which is the entrypoint for kernel
provisioning, run the following command from the Go module root (e.g.,
`go/src/infra`):

```bash
go build go.chromium.org/infra/cros/cmd/cft/provision/foil-provision
```

## High-Level Workflow

The tool executes a sequence of states to perform the provisioning:

1.  **Initialization**:

    *   Reads and saves the device's original GBB (Google Binary Block) flags to
        be restored at the end of the process.

2.  **Download Artifacts**:

    *   Downloads all specified kernel prebuilt images (e.g., `boot.img`,
        `vendor_boot.img`, `dlkm.img`).
    *   Downloads the necessary host-side tools from the same build as the
        device's OS image:
        *   `fastboot` binary.
        *   `otatools.zip`, which contains `avbtool`, `unpack_bootimg`, and
            `mkbootimg`.

3.  **Device Preparation**:

    *   **Enable Dev Switch**: Modifies the GBB flags to force the device's
        developer switch ON. This is used to enable `fastbootd`.
    *   **Pull VBMeta Image**: Uses `adb` to pull the `vbmeta.img` from the
        device. This must be done before entering `fastbootd`, as the partition
        cannot be fetched from that mode.

4.  **Enter Fastbootd Mode**:

    *   Reboots the device into `fastbootd`, the userspace fastboot environment
        required for flashing logical partitions.

5.  **Modify Partitions & Update AVB Metadata**:

    *   **Reconstruct Images with Ramdisks (Host-side)**: For partitions that
        require updates via ramdisk fragments (e.g., `vendor_boot_a` with a new
        `dlkm` ramdisk), the following steps are performed on the host *before*
        any flashing:
        1.  **Fetch**: The original `vendor_boot.img` is fetched from the
            device.
        2.  **Unpack**: `unpack_bootimg` is used to extract the contents of the
            image. The original build arguments are captured.
        3.  **Replace**: The target ramdisk (e.g., `ramdisk_dlkm`) is replaced
            with the new, downloaded version.
        4.  **Repack**: `mkbootimg` is used with the captured arguments to
            create a new, updated `vendor_boot.img`.
        5.  **Sign**: `avbtool add_hash_footer` is called to add a new AVB hash
            footer to the repacked image.
        6.  The final, signed image is staged for flashing in the next step.
    *   **Update VBMeta**: After all partition images have been prepared (either
        downloaded directly or reconstructed on the host), `avbtool
        update_partition_descriptor` is used to update the main `vbmeta.img`
        with the new cryptographic digests of all the modified partitions.
    *   **Flash All Partitions**: The `KernelProvisionProvisionState` flashes
        all the final images—including whole partitions, reconstructed
        partitions, and the newly updated `vbmeta.img`—to the device in a
        single, consolidated step.

6.  **Exit Fastbootd Mode**:

    *   Reboots the device from `fastbootd` back into normal mode.

7.  **Cleanup**:

    *   Restores the original GBB flags that were saved during the
        initialization step.
