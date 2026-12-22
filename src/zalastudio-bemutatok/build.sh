#!/bin/sh
# Builds Zala Studio Bemutatók (the demo sites shown to prospects).
# Every folder in www/ is one demo, compiled into the program.
# Output: ../../adam-bemutatok/bin/bemutatok-linux-amd64 and -arm64 (what the Umbrel app runs).
# After building: raise `version` in adam-bemutatok/umbrel-app.yml, add a release note, commit, push.
set -e
cd "$(dirname "$0")"
go vet ./...
go test ./... >/dev/null
for a in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags "-s -w" -o ../../adam-bemutatok/bin/bemutatok-linux-$a .
done
echo "Done: adam-bemutatok/bin/. Now raise the version in adam-bemutatok/umbrel-app.yml."
