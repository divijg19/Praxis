#!/usr/bin/env bash
# Offline certification for install.sh: unattended, ownership, transitions and
# failure recovery. Interactive pseudo-terminal scenarios run in pty.lua.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
cd "$root"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

v0=v0.0.0
v1=v0.0.1
pkgdir="$work/release package"
mkdir -p "$pkgdir"

fail() {
    echo "INSTALLER TEST FAIL: $*" >&2
    exit 1
}

assert_link() {
    [[ -L $1 ]] || fail "missing symlink: $1"
    [[ $(readlink -- "$1") == "$2" ]] || fail "wrong link target: $1 -> $(readlink -- "$1") (expected $2)"
}

assert_no_path() {
    [[ ! -e $1 && ! -L $1 ]] || fail "unexpected path: $1"
}

build_fixture() {
    local version=$1
    local name="praxis-$version-linux-amd64"
    local dir="$pkgdir/$name"
    mkdir -p "$dir"
    go build -trimpath -ldflags "-X main.version=$version" -o "$dir/praxis" ./cmd/praxis
    cp README.md LICENSE "$dir/"
    cp -R plugin lua doc "$dir/"
    tar --sort=name --mtime='UTC 1970-01-01' --owner=0 --group=0 --numeric-owner \
        -C "$pkgdir" -czf "$pkgdir/$name.tar.gz" "$name"
}

build_fixture "$v0"
build_fixture "$v1"
cp install.sh "$pkgdir/install.sh"
(
    cd "$pkgdir"
    sha256sum "praxis-$v0-linux-amd64.tar.gz" "praxis-$v1-linux-amd64.tar.gz" install.sh >checksums.txt
)

home=
new_home() {
    home="$work/$1 home"
    mkdir -p "$home"
}

install_cmd() {
    env -u PRAXIS_BIN -u PRAXIS_INSTALL_DIR -u PRAXIS_CHALLENGE -u PRAXIS_DEV \
        HOME="$home" \
        XDG_DATA_HOME="$home/.local/share" \
        XDG_CONFIG_HOME="$home/.config" \
        XDG_STATE_HOME="$home/.local/state" \
        XDG_CACHE_HOME="$home/.cache" \
        PRAXIS_PACKAGE_DIR="$pkgdir" \
        sh "$root/install.sh" "$@" </dev/null
}

runtime_root() { printf '%s\n' "$home/.local/share/praxis-install"; }
package_link() { printf '%s\n' "$home/.local/share/nvim/site/pack/praxis/start/praxis"; }
launcher_link() { printf '%s\n' "$home/.local/bin/praxis"; }

assert_version() {
    local got
    got=$("$home/.local/bin/praxis" version)
    [[ $got == "Praxis $1 "* ]] || fail "unexpected version: $got"
}

safe_bin=
make_safe_bin() {
    local tool
    safe_bin="$work/safe-bin-$RANDOM"
    mkdir -p "$safe_bin"
    for tool in realpath flock readlink rm rmdir dirname basename mkdir grep wc ls nvim; do
        ln -s "$(command -v "$tool")" "$safe_bin/$tool"
    done
    if PATH="$safe_bin" command -v praxis >/dev/null 2>&1; then
        fail "praxis leaked into safe PATH"
    fi
}

verify_plugin() {
    local expected
    expected="$(runtime_root)/current/praxis"
    make_safe_bin
    (
        cd "$home"
        env -i \
            HOME="$home" \
            XDG_DATA_HOME="$home/.local/share" \
            XDG_CONFIG_HOME="$home/.config" \
            XDG_STATE_HOME="$home/.local/state" \
            XDG_CACHE_HOME="$home/.cache" \
            PATH="$safe_bin" \
            PRAXIS_EXPECTED_BIN="$expected" \
            "$safe_bin/nvim" --headless -i NONE -n \
            -c "luafile $root/tools/installer/verify-plugin.lua" -c 'cquit 1'
    )
}

echo "=== install: unattended mode is explicit ==="
new_home "no tty"
if install_cmd --yes >"$work/no-tty.log" 2>&1; then
    fail "unattended install without a mode succeeded"
fi
grep -q 'Choose --standalone, --plugin or --both' "$work/no-tty.log" || fail "missing unattended guidance"
assert_no_path "$(runtime_root)"
if install_cmd >"$work/no-tty.log" 2>&1; then
    fail "interactive install succeeded without a terminal"
fi
assert_no_path "$(runtime_root)"
echo "PASS unattended mode requires explicit selection"

echo "=== install: standalone ==="
new_home "standalone"
install_cmd --standalone --yes --version "$v0" >"$work/standalone.log"
assert_link "$(launcher_link)" "$(runtime_root)/current/praxis"
assert_no_path "$home/.local/share/nvim/site/pack/praxis/start/praxis"
assert_version "$v0"
[[ -s "$(runtime_root)/current/doc/tags" ]] || fail "help tags missing"
grep -q '^praxis[[:space:]]' "$(runtime_root)/current/doc/tags" || fail "help tag absent"
[[ $(find "$(runtime_root)/versions" -mindepth 1 -maxdepth 1 -type d | wc -l) -eq 1 ]] || fail "unexpected version count"
echo "PASS standalone launcher, runtime, help tags and no plugin side effect"

echo "=== install: plugin only without PATH ==="
new_home "plugin"
install_cmd --plugin --yes --version "$v0" >"$work/plugin.log"
assert_no_path "$(launcher_link)"
assert_link "$(package_link)" "$(runtime_root)/current"
assert_version_from="$("$(runtime_root)/current/praxis" version)"
[[ $assert_version_from == "Praxis $v0 "* ]] || fail "private engine wrong version: $assert_version_from"
verify_plugin
echo "PASS plugin-only install, private engine, deferred startup, help and :Praxis"

echo "=== install: both frontends ==="
new_home "both"
install_cmd --both --yes --version "$v0" >"$work/both.log"
assert_link "$(launcher_link)" "$(runtime_root)/current/praxis"
assert_link "$(package_link)" "$(runtime_root)/current"
assert_version "$v0"
verify_plugin
echo "PASS both frontends share one runtime and one progress location"

echo "=== install: all frontend transitions preserve progress ==="
new_home "transitions"
install_cmd --both --yes --version "$v0" >/dev/null
progress="$home/.local/share/praxis/progress.json"
mkdir -p "$(dirname "$progress")"
printf 'learner data\n' >"$progress"
transition() {
    local mode=$1 bin=$2 plugin=$3
    install_cmd "--$mode" --yes --version "$v0" >"$work/transition-$mode.log"
    if [[ $bin == yes ]]; then
        assert_link "$(launcher_link)" "$(runtime_root)/current/praxis"
    else
        assert_no_path "$(launcher_link)"
    fi
    if [[ $plugin == yes ]]; then
        assert_link "$(package_link)" "$(runtime_root)/current"
    else
        assert_no_path "$(package_link)"
    fi
    [[ $(cat "$progress") == 'learner data' ]] || fail "progress changed during $mode transition"
    if [[ $bin == yes ]]; then
        assert_version "$v0"
    fi
}
transition standalone yes no
transition plugin no yes
transition both yes yes
transition plugin no yes
transition standalone yes no
transition both yes yes
echo "PASS all six supported frontend transitions preserved progress"

echo "=== install: update, repair, ownership and offline uninstall ==="
new_home "lifecycle"
install_cmd --both --yes --version "$v0" >/dev/null
progress="$home/.local/share/praxis/progress.json"
mkdir -p "$(dirname "$progress")"
printf 'keep me\n' >"$progress"
install_cmd --update --yes --version "$v1" >"$work/update.log"
assert_version "$v1"
[[ $(find "$(runtime_root)/versions" -mindepth 1 -maxdepth 1 -type d | wc -l) -eq 1 ]] ||
    fail "upgrade leaked an old version directory"
[[ $(basename "$(readlink "$(runtime_root)/current")") == "$v1".* ]] || fail "current does not point to update"
[[ $(cat "$progress") == 'keep me' ]] || fail "progress changed during update"

rm "$(launcher_link)" "$(package_link)"
install_cmd --repair --yes >"$work/repair.log"
assert_link "$(launcher_link)" "$(runtime_root)/current/praxis"
assert_link "$(package_link)" "$(runtime_root)/current"
assert_version "$v1"
rm "$(runtime_root)/current/lua/praxis/init.lua"
install_cmd --repair --yes >"$work/repair-runtime.log"
[[ -s "$(runtime_root)/current/lua/praxis/init.lua" ]] || fail "repair did not restore runtime"
assert_version "$v1"
[[ $(cat "$progress") == 'keep me' ]] || fail "progress changed during repair"

make_safe_bin
unset PRAXIS_PACKAGE_DIR || true
env -i \
    HOME="$home" \
    XDG_DATA_HOME="$home/.local/share" \
    XDG_CONFIG_HOME="$home/.config" \
    PATH="$safe_bin" \
    /bin/sh "$root/install.sh" --uninstall --yes >"$work/uninstall.log" </dev/null
assert_no_path "$(launcher_link)"
assert_no_path "$(package_link)"
assert_no_path "$(runtime_root)"
[[ $(cat "$progress") == 'keep me' ]] || fail "uninstall removed progress"
echo "PASS update, repair, offline uninstall and progress preservation"

echo "=== install: ownership conflicts and failed verification ==="
new_home "conflict"
mkdir -p "$home/.local/bin"
printf 'my own launcher\n' >"$(launcher_link)"
if install_cmd --standalone --yes --version "$v0" >"$work/conflict.log" 2>&1; then
    fail "installer overwrote a foreign launcher"
fi
grep -q 'Refusing to replace' "$work/conflict.log" || fail "missing conflict diagnostic"
[[ $(cat "$(launcher_link)") == 'my own launcher' ]] || fail "foreign launcher was modified"
rm "$(launcher_link)"
mkdir -p "$home/.local/share/nvim/site/pack/other/start/praxis"
if install_cmd --plugin --yes --version "$v0" >"$work/conflict-plugin.log" 2>&1; then
    fail "installer ignored another native package"
fi
grep -q 'Existing native plugin' "$work/conflict-plugin.log" || fail "missing native package diagnostic"
assert_no_path "$(package_link)"
rm -rf "$home/.local/share/nvim/site/pack/other"

badpkg="$work/bad package"
cp -R "$pkgdir" "$badpkg"
printf 'tampered\n' >>"$badpkg/praxis-$v0-linux-amd64.tar.gz"
new_home "checksum"
if env -u PRAXIS_BIN -u PRAXIS_INSTALL_DIR HOME="$home" \
    XDG_DATA_HOME="$home/.local/share" XDG_CONFIG_HOME="$home/.config" \
    PRAXIS_PACKAGE_DIR="$badpkg" \
    sh "$root/install.sh" --standalone --yes --version "$v0" >"$work/checksum.log" 2>&1 </dev/null; then
    fail "tampered archive was accepted"
fi
assert_no_path "$(launcher_link)"
assert_no_path "$(runtime_root)/current"
[[ -z $(find "$(runtime_root)/versions" -mindepth 1 -maxdepth 1 2>/dev/null || true) ]] ||
    fail "failed install left a version tree"
echo "PASS ownership protection and checksum failure leave user files/state intact"

echo "=== install: dry run, engine only, plugin manager and validation ==="
new_home "dry run"
install_cmd --both --yes --version "$v0" --dry-run >"$work/dry.log"
grep -q 'Runtime:' "$work/dry.log" || fail "dry run did not print plan"
assert_no_path "$(launcher_link)"
assert_no_path "$(package_link)"
assert_no_path "$(runtime_root)"

new_home "engine"
install_cmd --engine-only --yes --version "$v0" >"$work/engine.log"
assert_no_path "$(launcher_link)"
assert_no_path "$(package_link)"
[[ -x "$(runtime_root)/current/praxis" ]] || fail "private engine missing"
make_safe_bin
(
    cd "$home"
    env -i \
        HOME="$home" \
        XDG_DATA_HOME="$home/.local/share" \
        XDG_CONFIG_HOME="$home/.config" \
        XDG_STATE_HOME="$home/.local/state" \
        XDG_CACHE_HOME="$home/.cache" \
        PATH="$safe_bin" \
        PRAXIS_PLUGIN_ROOT="$root" \
        PRAXIS_EXPECTED_BIN="$(runtime_root)/current/praxis" \
        "$safe_bin/nvim" --headless -u NONE -i NONE -n \
        -c "luafile $root/tools/installer/verify-engine.lua" -c 'cquit 1'
)

new_home "invalid"
if install_cmd --standalone --plugin --yes >"$work/invalid.log" 2>&1; then
    fail "conflicting modes accepted"
fi
if install_cmd --standalone --yes --version nope >"$work/invalid.log" 2>&1; then
    fail "invalid version accepted"
fi
if install_cmd --not-a-flag >"$work/invalid.log" 2>&1; then
    fail "unknown flag accepted"
fi
install_cmd --uninstall --yes >"$work/nothing.log"
grep -q 'Nothing installed' "$work/nothing.log" || fail "empty uninstall was not explained"
echo "PASS dry run, engine-only plugin-manager runtime and argument validation"

echo "=== install: interactive terminal scenarios ==="
PRAXIS_TEST_ROOT="$root" PRAXIS_TEST_WORK="$work" PRAXIS_TEST_PACKAGE_DIR="$pkgdir" \
    PRAXIS_TEST_VERSION="$v0" PRAXIS_TEST_NVIM="$(command -v nvim)" \
    nvim --headless -u NONE -i NONE -n -l "$root/tools/installer/pty.lua"

echo "=== INSTALLER CERTIFIED ==="
