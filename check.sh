#!/bin/sh
# Checks every program in this store without touching bin/: gofmt, go vet, go test and a test build,
# plus a syntax check of the TV Remote and the LED Control page. Run it before every commit: ./check.sh
cd "$(dirname "$0")" || exit 1
fail=0
check() { # check <dir>: prints problems, returns non-zero on any
  ( cd "$1" || exit 1
    f=$(gofmt -l .); [ -n "$f" ] && { echo "not gofmt-ed: $f"; exit 1; }
    go vet ./... && go test ./... >/tmp/check-test.log 2>&1 || { cat /tmp/check-test.log; exit 1; }
    go build -o /dev/null . )
}
for d in src/*/; do
  name=$(basename "$d")
  if out=$(check "$d" 2>&1); then echo "ok   $name"; else echo "FAIL $name"; echo "$out"; fail=1; fi
done
# LED Control runs on Windows: type-check that build too.
if (cd src/led-control && GOOS=windows GOARCH=amd64 go vet ./...); then echo "ok   led-control (windows)"; else echo "FAIL led-control (windows)"; fail=1; fi
if command -v node >/dev/null; then
  if node --check adam-tv-remote/server.js; then echo "ok   tv-remote"; else fail=1; fi
  if node --check src/led-control/web/app.js; then echo "ok   led-control page"; else fail=1; fi
fi
if [ "$fail" = 0 ]; then echo "All good."; else echo "Something failed."; exit 1; fi
