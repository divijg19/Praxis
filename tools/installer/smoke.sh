#!/usr/bin/env bash
# Exercise both-frontend installation from local or published release assets.
set -euo pipefail

mode=${1:?usage: smoke.sh local|public VERSION [PACKAGE_DIR]}
version=${2:?version required}
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

home="$work/home with space"
mkdir -p "$home"
export HOME="$home"
export XDG_DATA_HOME="$home/.local/share"
export XDG_CONFIG_HOME="$home/.config"
export XDG_STATE_HOME="$home/.local/state"
export XDG_CACHE_HOME="$home/.cache"
# Keep tool locations (such as an installed Neovim) but remove any directory
# that could shadow the plugin's paired engine resolution.
clean_path=
old_ifs=$IFS
IFS=:
for dir in $PATH; do
    if [ -n "$dir" ] && [ ! -x "$dir/praxis" ]; then
        clean_path="${clean_path:+$clean_path:}$dir"
    fi
done
IFS=$old_ifs
export PATH="$clean_path"
unset PRAXIS_BIN PRAXIS_PACKAGE_DIR PRAXIS_INSTALL_DIR PRAXIS_CHALLENGE
unset PRAXIS_PROTOCOL PRAXIS_ERRORS GH_TOKEN GITHUB_TOKEN

script="$work/install.sh"
case $mode in
    local)
        package_dir=${3:?local package directory required}
        cp "$root/install.sh" "$script"
        cat "$script" | PRAXIS_PACKAGE_DIR="$package_dir" sh -s -- --both --yes \
            --version "$version" --bin-dir "$home/bin"
        ;;
    public)
        url="https://github.com/divijg19/Praxis/releases/download/$version/install.sh"
        curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$url" -o "$script"
        cat "$script" | sh -s -- --both --yes --version "$version" --bin-dir "$home/bin"
        ;;
    *)
        echo "Unknown smoke mode: $mode" >&2
        exit 1
        ;;
esac

identity=$("$home/bin/praxis" version)
case $identity in
    "Praxis $version "*) ;;
    *)
        echo "Unexpected installed version: $identity" >&2
        exit 1
        ;;
esac

(
    cd "$home"
    PRAXIS_EXPECTED_BIN="$XDG_DATA_HOME/praxis-install/current/praxis" nvim \
        --headless -i NONE -n \
        -c "luafile $root/tools/installer/verify-plugin.lua" -c 'cquit 1'
)

mkdir -p "$XDG_DATA_HOME/praxis/v0.5"
printf 'current\n' >"$XDG_DATA_HOME/praxis/v0.5/progress.json"
printf 'preserved\n' >"$XDG_DATA_HOME/praxis/progress.json"
sh "$script" --uninstall --yes
test ! -e "$home/bin/praxis"
test ! -e "$XDG_DATA_HOME/nvim/site/pack/praxis/start/praxis"
test ! -e "$XDG_DATA_HOME/praxis-install"
test "$(cat "$XDG_DATA_HOME/praxis/progress.json")" = preserved
test "$(cat "$XDG_DATA_HOME/praxis/v0.5/progress.json")" = current
printf 'PASS %s installation, plugin practice, offline uninstall and progress preservation (%s)\n' "$mode" "$version"
