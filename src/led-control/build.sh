#!/bin/sh
# Builds LED Control, the PC program that drives the Lotus Lantern LED strips over Bluetooth.
# Output: ../../led-control/LED-Control.exe (Windows, 64-bit). The page (web/) is compiled in.
# Needs the Go module proxy once to fetch tinygo.org/x/bluetooth (see go.sum).
# After building: raise `const version` in main.go, add a line to led-control/README.md, commit, push.
set -e
cd "$(dirname "$0")"
export GOTOOLCHAIN=local
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
go test ./... >/dev/null
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../../led-control/LED-Control.exe .
echo "Done: led-control/LED-Control.exe"
