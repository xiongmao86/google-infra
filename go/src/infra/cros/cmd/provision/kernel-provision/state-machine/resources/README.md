# Static resources for kernel provisioning

## `kernel_subkey.pem`

`kernel_subkey.pem` is the private key used for signing vbmeta.img. Even though
it is called a "private key", it is actually fully public: it is the same as
https://chromium.googlesource.com/chromiumos/platform/vboot_reference/+/refs/heads/main/tests/devkeys/kernel_subkey.vbprivk,
but formatted as .pem instead of .vbprivk. We use it as a private key because
Android's verification model requires vbmeta to be signed by a private key, even
though that's not how ChromeOS establishes its chain of trust.
