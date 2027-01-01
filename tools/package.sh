#!/usr/bin/env bash
# Build and certify the Linux amd64 release assets.
# Usage: bash tools/package.sh vX.Y.Z <output directory>
set -euo pipefail

version=${1:?version required}
out=${2:?output directory required}
layout_only=no
if [[ ${3:-} == --layout-only ]]; then
    layout_only=yes
elif [[ -n ${3:-} ]]; then
    echo "Unknown option: $3" >&2
    exit 1
fi
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
    echo "Expected vX.Y.Z" >&2; exit 1
}
[[ $(go env GOOS)/$(go env GOARCH) == linux/amd64 ]] || {
    echo "Release packaging requires linux/amd64" >&2
    exit 1
}
for tool in nvim go sha256sum tar; do
    command -v "$tool" >/dev/null || {
        echo "Missing command: $tool" >&2; exit 1
    }
done
mkdir -p "$out"
out=$(realpath "$out")
name="praxis-$version-linux-amd64"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root="$work/$name"
mkdir -p "$root" "$work/extracted"
cp README.md LICENSE "$root/"
cp -R plugin lua doc "$root/"
go build -trimpath -ldflags "-X main.version=$version" -o "$root/praxis" ./cmd/praxis
tar --sort=name --mtime='UTC 1970-01-01' --owner=0 --group=0 --numeric-owner -C "$work" -czf "$work/$name.tar.gz" "$name"
(
    cd "$work"
    tar -C extracted -xzf "$name.tar.gz"
)
driver="$PWD/tools/verify/standalone.lua"
if [[ $layout_only == no ]]; then
    export PRAXIS_FIXTURES="$work/exercises.json"
    go run ./tools/fixtures >"$PRAXIS_FIXTURES"
fi
plugin_check="$PWD/tools/installer/verify-engine.lua"
(
    cd "$work/extracted/$name"
    test -x praxis
    [[ $(./praxis version) == "Praxis $version "* ]]
    ./praxis help >/dev/null
    XDG_DATA_HOME="$work/doctor" ./praxis doctor >/dev/null
    XDG_DATA_HOME="$work/plugin-data" PRAXIS_BIN="$PWD/praxis" PRAXIS_PLUGIN_ROOT="$PWD" PRAXIS_EXPECTED_BIN="$PWD/praxis" \
        nvim --headless -u NONE -i NONE -n -c "luafile $plugin_check" -c 'cquit 1'
    if [[ $layout_only == no ]]; then
        export PRAXIS_BIN="$PWD/praxis" PRAXIS_TEST_PLUGIN="$PWD" PRAXIS_VERIFY_DATA="$work/test"
        nvim --headless -u NONE -i NONE -n -l "$driver"
    fi
)
cp "$work/$name.tar.gz" "$out/"
cp install.sh "$out/install.sh"
(
    cd "$out"
    sha256sum "$name.tar.gz" install.sh >checksums.txt
    sha256sum -c checksums.txt
)
printf 'Packaged %s in %s\n' "$name" "$out"
