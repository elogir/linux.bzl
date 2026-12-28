"""Release metadata for prebuilt kconfig repository-rule tools.

Each archive must extract the requested host executables at its root.
"""

visibility("//...")

KCONFIG_TOOL_VERSION = "v0.0.25-local.4"

_RELEASE_BASE_URL = "https://github.com/hermeticbuild/linux.bzl/releases/download/kconfig-v0.0.25"

KCONFIG_TOOL_RELEASES = {
    "darwin_amd64": struct(
        integrity = "sha256-GhR5hIM7YJUX5AO9Mno6bz0JdIN7Wc3j79bzEOAegSs=",
        urls = ["{}/kconfig-darwin-amd64.tar.zst".format(_RELEASE_BASE_URL)],
    ),
    "darwin_arm64": struct(
        integrity = "sha256-tYpRGmPlI5UgW0ef3Y0Ta6BhJyob1ZepfOLPI6pF7Bg=",
        urls = ["{}/kconfig-darwin-arm64.tar.zst".format(_RELEASE_BASE_URL)],
    ),
    "linux_amd64": struct(
        integrity = "sha256-FwFEx2+6LCFEls7pf+HdnOcU/7zJQiLkt9AA+2AMNfU=",
        urls = ["file:///home/raphael/Git-Repos/linux.bzl/dist/kconfig-linux-amd64.tar.zst"],
    ),
    "linux_arm64": struct(
        integrity = "sha256-yGLkjLqRbSTul3+VP+J6Ll1KaS8kGDNG63YLhDmy0Jk=",
        urls = ["{}/kconfig-linux-arm64.tar.zst".format(_RELEASE_BASE_URL)],
    ),
    "windows_amd64": struct(
        integrity = "sha256-x822heO9F88N9Qrjjat7wMmD6T4Is2uv6ysCr6duZ/Y=",
        urls = ["{}/kconfig-windows-amd64.tar.zst".format(_RELEASE_BASE_URL)],
    ),
    "windows_arm64": struct(
        integrity = "sha256-yShDQNvgmwbhZjyX2prDIVMolMWfnR9nBleEiZp6SEw=",
        urls = ["{}/kconfig-windows-arm64.tar.zst".format(_RELEASE_BASE_URL)],
    ),
}
