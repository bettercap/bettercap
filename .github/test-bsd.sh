#!/bin/sh
set -eu
export PATH="/usr/pkg/bin:/usr/pkg/sbin:$PATH"

# NetBSD pkgsrc installs the toolchain as go127 (no plain "go" symlink).
GO=go
if [ -x /usr/pkg/go127/bin/go ]; then
    GO=/usr/pkg/go127/bin/go
elif ! command -v "$GO" >/dev/null 2>&1 && command -v go127 >/dev/null 2>&1; then
    GO=go127
fi

"$GO" version
pkg-config --modversion libusb-1.0
"$GO" build -o ./bettercap .
./bettercap -version
"$GO" test ./routing ./firewall ./network ./modules/packet_proxy
