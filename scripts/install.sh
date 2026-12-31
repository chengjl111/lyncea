#!/bin/sh
set -eu
umask 077

repo="${LYNCEA_REPO:-chengjl111/lyncea}"
version="${LYNCEA_VERSION:-latest}"
target="${LYNCEA_INSTALL_DIR:-}"
source_file=''
source_dir=''

fail() { printf 'lyncea: %s\n' "$*" >&2; exit 1; }
while [ "$#" -gt 0 ]; do
  case "$1" in
    -h|--help)
      echo 'Usage: sh install.sh [--version vX.Y.Z] [--install-dir DIR] [--from-dir DIR | --from-file TRUSTED_BINARY]'
      exit 0 ;;
    --version|--install-dir|--from-file|--from-dir)
      [ "$#" -gt 1 ] && [ -n "$2" ] || fail "missing value for $1"
      case "$1" in
        --version) version=$2 ;;
        --install-dir) target=$2 ;;
        --from-file) source_file=$2 ;;
        --from-dir) source_dir=$2 ;;
      esac
      shift 2 ;;
    *) fail "unknown argument: $1" ;;
  esac
done

[ "$(uname -s)" = Linux ] || fail 'Linux is required'
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) fail "unsupported architecture: $(uname -m)" ;;
esac
if [ -z "$target" ]; then
  if [ "$(id -u)" = 0 ]; then target=/usr/local/bin; else target="${HOME:?}/.local/bin"; fi
fi
case "$target" in /*) ;; *) fail 'the installation directory must be absolute' ;; esac
[ -z "$source_file" ] || [ -z "$source_dir" ] || fail 'choose only one local source'

tmp=$(mktemp -d)
pending=''
cleanup() {
  if [ -n "$pending" ]; then rm -f -- "$pending"; fi
  rm -rf -- "$tmp"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
asset="lyncea_linux_${arch}.tar.gz"
if [ -n "$source_file" ]; then
  [ -f "$source_file" ] || fail 'binary not found'
  cp -- "$source_file" "$tmp/lyncea"
else
  if [ -n "$source_dir" ]; then
    cp -- "$source_dir/$asset" "$tmp/$asset"
    cp -- "$source_dir/checksums.txt" "$tmp/checksums.txt"
  else
    command -v curl >/dev/null 2>&1 || fail 'curl is required'
    case "$repo" in *[!a-zA-Z0-9_./-]*|*..*|/*) fail 'invalid repository' ;; esac
    case "$version" in
      latest) url="https://github.com/$repo/releases/latest/download" ;;
      *[!a-zA-Z0-9_.-]*|*..*) fail 'invalid version' ;;
      v[0-9]*) url="https://github.com/$repo/releases/download/$version" ;;
      *) fail 'use a tag such as v0.2.0' ;;
    esac
    for name in "$asset" checksums.txt; do
      curl --proto '=https' --proto-redir '=https' -fsSL --retry 2 --connect-timeout 15 --max-time 180 "$url/$name" -o "$tmp/$name"
    done
  fi
  expected=$(awk -v name="$asset" '$2==name {print $1}' "$tmp/checksums.txt")
  [ -n "$expected" ] || fail 'missing release checksum'
  actual=$(sha256sum "$tmp/$asset")
  [ "${actual%% *}" = "$expected" ] || fail 'SHA256 mismatch'
  tar -xOzf "$tmp/$asset" lyncea >"$tmp/lyncea"
fi
chmod 0700 "$tmp/lyncea"
found=$("$tmp/lyncea" version) || fail "incompatible Linux $arch binary"
if [ -z "$source_file" ] && [ "$version" != latest ]; then
  [ "$found" = "${version#v}" ] || fail 'release version mismatch'
fi
mkdir -p -- "$target"
pending=$(mktemp "$target/.lyncea.XXXXXXXX")
install -m 0755 "$tmp/lyncea" "$pending"
mv -fT -- "$pending" "$target/lyncea"
pending=''
printf 'Installed Lyncea %s (linux/%s) at %s/lyncea\n' "$found" "$arch" "$target"
case ":${PATH:-}:" in
  *:"$target":*) echo 'Run: lyncea top' ;;
  *) printf 'Run: "%s/lyncea" top\n' "$target" ;;
esac
