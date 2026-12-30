#!/usr/bin/env bash
# From the repository root: bash tools/package.sh vX.Y.Z <output directory>
set -euo pipefail
version=${1:?version required}
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Expected vX.Y.Z" >&2; exit 1; }
mkdir -p "${2:?output directory required}"
out=$(realpath "$2")
name="praxis-$version-$(go env GOOS)-$(go env GOARCH)"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/$name
mkdir -p "$root/nvim" "$work/extracted"
cp README.md LICENSE "$root/"
cp -R nvim/lua nvim/plugin "$root/nvim/"
go build -trimpath -ldflags "-X main.version=$version" -o "$root/praxis" ./cmd/praxis
tar -C "$work" -czf "$work/$name.tar.gz" "$name"
(
  cd "$work"
  sha256sum "$name.tar.gz" > "$name.tar.gz.sha256"
  sha256sum -c "$name.tar.gz.sha256"
  tar -C extracted -xzf "$name.tar.gz"
)
driver="$PWD/tools/verify/standalone.lua"
(
  cd "$work/extracted/$name"
  test -x praxis
  [[ $(./praxis version) == "Praxis $version "* ]]
  XDG_DATA_HOME="$work/doctor" ./praxis doctor
  export PRAXIS_BIN="$PWD/praxis" PRAXIS_VERIFY_DATA="$work/test"
  nvim --headless -u NONE -i NONE -n -l "$driver"
)
cp "$work/$name.tar.gz" "$work/$name.tar.gz.sha256" "$out/"
