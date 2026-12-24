#!/bin/sh
# Builds Hub. The page (web/) is compiled in. Output: ../../adam-hub/bin/ (what the Umbrel app runs).
# After building: raise `version` in adam-hub/umbrel-app.yml and `const version` in main.go.
set -e
cd "$(dirname "$0")"
go vet ./...
go test ./... >/dev/null
mkdir -p ../../adam-hub/bin
for a in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags "-s -w" -o ../../adam-hub/bin/hub-linux-$a .
done
echo "Done: adam-hub/bin/. Now raise the version in adam-hub/umbrel-app.yml."
