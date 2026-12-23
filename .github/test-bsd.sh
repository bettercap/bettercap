#!/bin/sh
set -eu

go version
pkg-config --modversion libusb-1.0
go build -o ./bettercap .
./bettercap -version
go test ./routing ./firewall ./network ./modules/packet_proxy
