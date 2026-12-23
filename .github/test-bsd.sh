#!/bin/sh
set -eu

go version
go build -o ./bettercap .
./bettercap -version
go test ./routing ./firewall ./network ./modules/packet_proxy
