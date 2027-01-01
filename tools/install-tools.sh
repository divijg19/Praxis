#!/usr/bin/env bash
# Install pinned Go tools into GOPATH/bin and prebuilt tools into ~/.local/bin.
set -euo pipefail

[[ $(uname -s)/$(uname -m) == Linux/x86_64 ]] || {
    echo "Tool installation supports Linux x86_64 only" >&2
    exit 1
}
for tool in go curl sha256sum tar unzip install mktemp; do
    command -v "$tool" >/dev/null || {
        echo "Missing command: $tool" >&2; exit 1
    }
done

go_dest="$(go env GOPATH)/bin"
prebuilt_dest="$HOME/.local/bin"
mkdir -p "$go_dest" "$prebuilt_dest"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fetch() {
    local url=$1 digest=$2 output=$3
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 -o "$work/$output" "$url"
    printf '%s  %s\n' "$digest" "$work/$output" | sha256sum -c - >/dev/null
}

GOBIN="$go_dest" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOBIN="$go_dest" go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

fetch https://github.com/JohnnyMorganz/StyLua/releases/download/v2.7.0/stylua-linux-x86_64.zip \
    0614b17b21f02f8ac6f39723c5a2f1920c3421ecefa4e5a79e0e7a871d821849 stylua.zip
fetch https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.linux.x86_64.tar.gz \
    11b3672390576d2dc9d7172d52d51a90f917100b07e0f840a1a96bcc6bc9294e shellcheck.tar.gz
fetch https://github.com/mvdan/sh/releases/download/v3.15.0/shfmt_v3.15.0_linux_amd64 \
    f2492d84c0608cccadabf7b1f94f0b669352f17c5d19ecac5f1418b6835f5e41 shfmt
fetch https://github.com/xmake-io/xmake/releases/download/v3.1.3/xmake-bundle-v3.1.3.linux.x86_64 \
    7bafe5bfde5cd57bc961c4fd6fe1b8bc20b349ee02cdbc9b45d63f44daa621af xmake

mkdir -p "$work/stylua" "$work/shellcheck"
unzip -q "$work/stylua.zip" stylua -d "$work/stylua"
tar -xzf "$work/shellcheck.tar.gz" -C "$work/shellcheck"
install -m 0755 "$work/stylua/stylua" "$prebuilt_dest/stylua"
install -m 0755 "$work/shellcheck/shellcheck-v0.12.0/shellcheck" "$prebuilt_dest/shellcheck"
install -m 0755 "$work/shfmt" "$prebuilt_dest/shfmt"
install -m 0755 "$work/xmake" "$prebuilt_dest/xmake"

for tool in stylua shellcheck shfmt xmake; do
    if [[ -e "$go_dest/$tool" ]]; then
        printf 'Warning: legacy prebuilt tool remains at %s/%s; remove it if it is not managed elsewhere\n' \
            "$go_dest" "$tool" >&2
    fi
done

printf 'Installed Go tools in %s\n' "$go_dest"
printf 'Installed prebuilt tools in %s\n' "$prebuilt_dest"
"$prebuilt_dest/stylua" --version
"$prebuilt_dest/shellcheck" --version | sed -n '2p'
"$prebuilt_dest/shfmt" --version
"$go_dest/golangci-lint" version
"$go_dest/actionlint" -version | sed -n '1p'
"$prebuilt_dest/xmake" --version | sed -n '1p'
