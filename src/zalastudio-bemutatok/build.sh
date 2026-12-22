#!/bin/sh
# Builds Zala Studio Bemutatók (the demo sites shown to prospects).
# Every folder in www/ is one demo, compiled into the program. www/apartman-alma-713 is a copy of
# ../alma713-weboldal/www made here: edit it there, never in the copy.
# Output: ../../adam-bemutatok/bin/bemutatok-linux-amd64 and -arm64 (what the Umbrel app runs).
# After building: raise `version` in adam-bemutatok/umbrel-app.yml, add a release note, commit, push.
set -e
cd "$(dirname "$0")"
rm -rf www/apartman-alma-713
cp -R ../alma713-weboldal/www www/apartman-alma-713
go vet ./...
go test ./... >/dev/null
for a in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags "-s -w" -o ../../adam-bemutatok/bin/bemutatok-linux-$a .
done
echo "Done: adam-bemutatok/bin/. Now raise the version in adam-bemutatok/umbrel-app.yml."
