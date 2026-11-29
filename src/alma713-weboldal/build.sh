#!/bin/sh
# Builds the Apartman Alma 713 website (Zalakaros).
# The website files in www/ are compiled into the program.
# Output: ../../adam-alma713/bin/alma713-weboldal-linux-amd64 and -arm64 (what the Umbrel app runs).
# After building: raise `version` in adam-alma713/umbrel-app.yml, add a release note, commit, push.
set -e
cd "$(dirname "$0")"
go vet ./...
go test ./... >/dev/null
for a in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags "-s -w" -o ../../adam-alma713/bin/alma713-weboldal-linux-$a .
done
echo "Done: adam-alma713/bin/. Now raise the version in adam-alma713/umbrel-app.yml."
