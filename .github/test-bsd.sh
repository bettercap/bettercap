#!/bin/sh
set -eu
export PATH="/usr/pkg/bin:/usr/pkg/sbin:$PATH"

go version
pkg-config --modversion libusb-1.0
go build -o ./bettercap .
./bettercap -version
go test ./routing ./firewall ./network ./modules/packet_proxy
