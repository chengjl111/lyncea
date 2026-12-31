#!/bin/sh
# Exercise both native installation and a failed update using local artifacts.
set -eu
dir=$(mktemp -d)
trap 'rm -rf -- "$dir"' EXIT
sh -n scripts/install.sh
sh scripts/install.sh --from-dir "$1" --install-dir "$dir/bin"
"$dir/bin/lyncea" version
"$dir/bin/lyncea" top --once >"$dir/frame"
grep -q 'LYNCEA' "$dir/frame"
"$dir/bin/lyncea" diagnose --fixture tests/fixtures/abnormal.json --export "$dir/sample.zip" >"$dir/report"
grep -q 'cpu.usage.high' "$dir/report"
"$dir/bin/lyncea" replay "$dir/sample.zip" --format json >"$dir/replay"
grep -q '"critical_findings": 1' "$dir/replay"
before=$(sha256sum "$dir/bin/lyncea")
cp "$1"/lyncea_linux_*.tar.gz "$dir/"
sed 's/^[a-f0-9]*/deadbeef/' "$1/checksums.txt" >"$dir/checksums.txt"
if sh scripts/install.sh --from-dir "$dir" --install-dir "$dir/bin"; then
  echo 'Invalid checksum was accepted' >&2
  exit 1
fi
[ "$before" = "$(sha256sum "$dir/bin/lyncea")" ]
echo 'Install, snapshot, replay and rejected update passed.'
