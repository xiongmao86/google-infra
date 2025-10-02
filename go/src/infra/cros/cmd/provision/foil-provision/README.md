# Foil Provision

`foil-provision` is a tool for installing and updating Android-based operating
systems on devices that use ChromeOS firmware (e.g., coreboot/depthcharge). The
tool's entrypoint is located at
`go.chromium.org/infra/cros/cmd/cft/provision/foil-provision`, but the core
logic resides in this package.

## Core Concepts

The tool supports two primary provisioning methods.

### 1. Crossover Provisioning

This method is used for initial OS installation or for force-flashing a device
from a bare-bones ChromeOS firmware environment. It uses `servo` to boot a
temporary provisioning kernel, which then prepares the device and runs an
installer (`al-install`) to fetch and flash the complete OS from a cache server.

### 2. OTA (Over-the-Air) Update

For devices already running a compatible OS, this method performs an in-place
update. It uses `adb` to communicate with the device and trigger the
`update_engine` to apply the update package.

> **Note: Current Behavior** Due to ongoing stability work (b/378974495), the
> tool currently defaults to Crossover Provisioning even if a compatible OS is
> already present. This ensures the device starts from a clean, known state. If
> the OTA update process is attempted and fails, the tool will also
> automatically fall back to the Crossover method.

### Kernel Provisioning

As an optional feature, `foil-provision` can install a new kernel and associated
partitions (e.g., `boot`, `system_dlkm`, `vendor_dlkm`) alongside the main OS.
This is useful for testing kernel changes without re-flashing the entire system.
This feature is configured via the `kernelPrebuilts` section in the installation
configuration and is used during Crossover Provisioning.

## Prerequisites

To run `foil-provision` locally, the following services must be running and
accessible:

*   **Cache Server:** An instance of `cacheserver` with access to the required
    Android builds.
*   **`cros-servod`:** A `servod` instance connected to the target device,
    typically running on a labstation accessible via SSH.

## Usage

`foil-provision` can be run as a standalone command-line tool or as a server
that listens for gRPC requests.

### CLI Mode

To run a single provisioning task, provide JSON configuration files for the
installation (`--install`) and the device/server setup (`--startup`).

**Command:** ```bash

# Run from within the Go module (e.g., go/src/infra)

go run go.chromium.org/infra/cros/cmd/cft/provision/foil-provision cli --install
install.json --startup startup.json ```

### Server Mode

To run as a persistent service that listens for gRPC requests: `bash go run
go.chromium.org/infra/cros/cmd/cft/provision/foil-provision server --port 8080
--log-path /var/log/foil-provision/`

## Configuration

### `install.json` (Installation Parameters)

This file specifies what to install on the device.

```json
{
    "imagePath": {
        "hostType": "GS",
        "path": "android-build/build_explorer/artifacts_list/14099659/brya-trunk_staging-userdebug/brya-ota-14099659.zip"
    },
    "kernelPrebuilts": {
        "partitionImages": [
            {
                "partitionName": "boot_a",
                "imagePath": {
                    "hostType": "ANDROID_BUILD",
                    "path": "android-build/build_explorer/artifacts_list/14134126/brya/boot.img"
                }
            },
            {
                "partitionName": "system_dlkm_a",
                "imagePath": {
                    "hostType": "ANDROID_BUILD",
                    "path": "android-build/build_explorer/artifacts_list/14134126/brya/system_dlkm.flatten.erofs.img"
                }
            },
            {
                "partitionName": "vendor_dlkm_a",
                "imagePath": {
                    "hostType": "ANDROID_BUILD",
                    "path": "android-build/build_explorer/artifacts_list/14134126/brya/vendor_dlkm.flatten.img"
                }
            },
            {
                "partitionName": "vendor_boot_a",
                "imagePath": {
                    "hostType": "ANDROID_BUILD",
                    "path": "android-build/build_explorer/artifacts_list/14134126/brya/initramfs.img"
                },
                "ramdiskName": "dlkm"
            }
        ]
    }
}
```

*   `imagePath`: Path to the main OS image (OTA package).
*   `kernelPrebuilts` (Optional): Specifies custom kernel and ramdisk images to
    be flashed to their respective partitions during Crossover Provisioning.
    *   `partitionName`: The target partition (e.g., `boot_a`).
    *   `imagePath`: Path to the partition image file.
    *   `ramdiskName`: If specified, flashes the image as a ramdisk fragment
        within the specified partition (e.g., `vendor_boot_a`).

### `startup.json` (Device and Environment Setup)

This file provides information about the device under test (DUT) and the
services it needs to connect to.

```json
{
    "dut": {
        "chromeos": {
            "ssh": {
                "address": "192.168.0.40",
                "port": 22
            },
            "dut_model": {
                "build_target": "brya",
                "model_name": "osiris"
            },
            "servo": {
                "present": true,
                "servod_address": {
                    "address": "localhost",
                    "port": 20686
                },
                "serial": "SERVOV4P1-S-2107251224"
            }
        },
        "cache_server": {
            "address": {
                "address": "10.0.0.104",
                "port": 8082
            }
        }
    },
    "servoNexusAddr": {
        "address": "localhost",
        "port": 8124
    }
}
```

*   `dut`: Contains all information about the device.
    *   `chromeos.ssh`: DUT's network address.
    *   `chromeos.dut_model`: The model and build target of the DUT.
    *   `chromeos.servo`: Details for connecting to the `servod` controlling the
        DUT.
    *   `cache_server`: Address of the cache server for downloading artifacts.
*   `servoNexusAddr`: Address for the Servo Nexus service, required for
    Crossover Provisioning.

## High-Level Workflow (State Machine)

The provisioning process follows a state machine with these key stages:

### 1. Pre-Init (OTA Only)

This stage prepares the device for a potential OTA update.

*   Establishes an `adb` connection and gains root access.
*   Retrieves the `update_engine` process ID.
*   Gets the current OS build version from the device.
*   Compares the device version with the target version to determine if an
    update is needed.

### 2. Install

*   **If OTA Update:**
    1.  Disables SELinux to allow the update.
    2.  Downloads the OTA package from the cache server.
    3.  Streams the package to the device's `update_engine`.
    4.  Reboots the device.
*   **If Crossover Provisioning:**
    1.  Boots a recovery kernel via `servo`.
    2.  Flashes the new OS.
    3.  If `kernelPrebuilts` are specified, they are also flashed during this
        process.
*   **Failure Fallback:** If the OTA process fails, the tool automatically
    attempts to recover by falling back to the Crossover Provisioning method.

### 3. Post-Install (OTA Only)

After a successful OTA and reboot, this stage verifies the result.

*   Waits for the device to come back online.
*   Retrieves the new OS version.
*   Verifies that the device is running the correct, newly installed OS version.
