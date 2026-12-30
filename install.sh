#!/bin/sh
# Praxis user installation for Linux amd64. Prompts never consume piped source.
set -eu
umask 022

usage() {
    cat <<'EOF'
Usage: sh install.sh [MODE] [OPTIONS]
  --standalone         Terminal launcher
  --plugin             Native Neovim package with private engine
  --both               Launcher and native package
  --engine-only        Private engine for a plugin manager
  --version vX.Y.Z     Pin a release (default: latest stable)
  --bin-dir DIR        Launcher directory
  --data-dir DIR       Private installation root, never the progress directory
  --plugin-dir DIR     Full native package path, including praxis
  --update             Update with the existing component selection
  --repair             Reinstall the selected version and restore missing links
  --uninstall          Remove managed components offline, keeping progress
  --dry-run            Show the plan without changing the installation
  --yes                Skip confirmation (requires explicit mode or operation)
  --help               Show this help
EOF
}

die() {
    printf 'Praxis: %s\n' "$*" >&2; exit 1
}
need() { command -v "$1" >/dev/null 2>&1 || die "Missing command: $1"; }
present() { [ -e "$1" ] || [ -L "$1" ]; }
owned_link() { [ -L "$1" ] && [ "$(readlink -- "$1")" = "$2" ]; }
valid_version() {
    printf '%s\n' "$1" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || return 1
    [ "$(printf '%s' "$1" | wc -l)" -eq 0 ]
}
has_bin() { [ "$1" = standalone ] || [ "$1" = both ]; }
has_plugin() { [ "$1" = plugin ] || [ "$1" = both ]; }

absolute() {
    [ -n "$1" ] || die "Path cannot be empty"
    if printf '%s' "$1" | LC_ALL=C grep -q '[[:cntrl:]]'; then die "Path contains a control character"; fi
    realpath -m -- "$1" || die "Cannot resolve path: $1"
}

ask() {
    printf '%s' "$1" >/dev/tty
    IFS= read -r answer </dev/tty || die "Cancelled"
}

choose() {
    cat <<'EOF'
How would you like to practice?
  1  Standalone     Run praxis in a clean terminal editor
  2  Neovim plugin  Use :Praxis in your existing editor
  3  Both           Share progress across both (recommended)
EOF
    while :; do
        ask 'Selection [1-3, default 3]: '
        case $answer in
            1) mode=standalone ;;
            2) mode=plugin ;;
            3 | '') mode=both ;;
            *) continue ;;
        esac
        break
    done
}

manage() {
    printf 'Installed: %s (%s)\n' "$old_version" "$old_mode"
    printf '%s\n' '1  Check for updates' '2  Change frontends' '3  Repair' '4  Uninstall' '5  Exit'
    while :; do
        ask 'Selection [1-5]: '
        case $answer in
            1) action=update ;;
            2) choose ;;
            3) action=repair ;;
            4) action=uninstall ;;
            5 | '') exit 0 ;;
            *) continue ;;
        esac
        break
    done
}

download() {
    curl --proto '=https' --proto-redir '=https' -fsSL --connect-timeout 10 --max-time 90 --retry 3 --retry-max-time 120 "$@"
}

resolve_version() {
    if [ -z "$version" ]; then
        url=$(download -o /dev/null -w '%{url_effective}' "$releases/latest") || die "Could not resolve latest release"
        version=${url##*/}
    fi
    valid_version "$version" || die "Expected a stable release tag vX.Y.Z"
}

# State is data, never shell code. Refuse unrecognized roots and pointers.
read_state() {
    old='' old_mode='' old_version='' old_bin='' old_plugin=''
    if present "$root/current"; then
        old=$(readlink -- "$root/current") || die "Invalid current link"
        printf '%s\n' "$old" | grep -Eq '^versions/v[0-9]+\.[0-9]+\.[0-9]+\.[a-zA-Z0-9]+$' || die "Invalid version directory"
        [ "$(realpath -m "$root/$old")" = "$root/$old" ] || die "Unsafe version directory"
        state=$root/$old/.praxis-managed
        [ -f "$state" ] && [ ! -L "$state" ] || die "Missing installation record"
        {
            read -r old_version && read -r old_mode && IFS= read -r old_bin && IFS= read -r old_plugin
        } <"$state" || die "Invalid installation record"
        valid_version "$old_version" || die "Invalid installed version"
        case $old_mode in standalone | plugin | both | engine-only) ;; *) die "Invalid installed mode" ;; esac
        case $old_bin in /*/praxis) ;; *) die "Invalid installed launcher" ;; esac
        case $old_plugin in /*) ;; *) die "Invalid installed package" ;; esac
    elif [ -d "$root" ] && [ -n "$(ls -A "$root")" ]; then
        die "Unrecognized nonempty installation root: $root"
    fi
}

check_destination() {
    if present "$1" && ! owned_link "$1" "$2"; then
        die "Refusing to replace $1. Remove the conflicting installation first."
    fi
}

unlink_owned() {
    if owned_link "$1" "$2"; then rm -- "$1"; fi
}

link_component() {
    if ! owned_link "$1" "$2"; then
        mkdir -p -- "$(dirname "$1")"
        ln -sT -- "$2" "$1"
    fi
}

activate() {
    ln -sT -- "$1" "$txn/current"
    mv -Tf -- "$txn/current" "$root/current"
}

cleanup() {
    status=$?
    trap - EXIT HUP INT TERM
    set +e
    if [ "$committed" = no ] && [ -n "$txn" ]; then
        if [ -n "$new" ] && owned_link "$root/current" "$new"; then
            if [ -n "$old" ]; then activate "$old"; else rm -- "$root/current"; fi
        fi
        if [ "$added_bin" = yes ]; then unlink_owned "$bin" "$target_bin"; fi
        if [ "$added_plugin" = yes ]; then unlink_owned "$plugin" "$target_plugin"; fi
        if [ -n "$new" ] && ! owned_link "$root/current" "$new"; then rm -rf -- "$root/${new:?}"; fi
    fi
    if [ -n "$txn" ]; then rm -rf -- "$txn"; fi
    if [ -n "$work" ]; then rm -rf -- "$work"; fi
    exit "$status"
}

stage() {
    name=praxis-$version-linux-amd64
    archive=$name.tar.gz
    work=$(mktemp -d)
    if [ -n "${PRAXIS_PACKAGE_DIR:-}" ]; then
        cp -- "$PRAXIS_PACKAGE_DIR/checksums.txt" "$PRAXIS_PACKAGE_DIR/$archive" "$work/"
    else
        need curl
        download -o "$work/checksums.txt" "$releases/download/$version/checksums.txt"
        download -o "$work/$archive" "$releases/download/$version/$archive"
    fi
    (
        cd "$work"
        digest=$(awk -v file="$archive" '$2==file {print $1}' checksums.txt)
        if [ "${#digest}" -ne 64 ] || ! printf '%s\n' "$digest" | grep -Eq '^[0-9a-f]{64}$'; then
            die "Missing or invalid checksum"
        fi
        printf '%s  %s\n' "$digest" "$archive" | sha256sum -c -
        tar -tzf "$archive" >paths
        awk -v dir="$name/" 'index($0,dir)!=1 || /(^|\/)\.\.?($|\/)/ {exit 1}' paths || die "Unsafe archive path"
        tar -tvzf "$archive" >listing
        if grep -qv '^[-d]' listing; then die "Unexpected archive member type"; fi
        tar --no-same-owner --no-same-permissions -xzf "$archive"
        for file in praxis plugin/praxis.lua lua/praxis/init.lua doc/praxis.txt; do
            [ -s "$name/$file" ] || die "Incomplete package: $file"
        done
        verify_binary "$work/$name/praxis"
    )
}

verify_binary() {
    identity=$("$1" version) || die "Engine could not start"
    case $identity in "Praxis $version "*) ;; *) die "Wrong engine version: $identity" ;; esac
}

# Never remove a tree just because a caller supplied its parent as --data-dir.
prune() {
    for dir in "$root"/versions/v*; do
        [ -d "$dir" ] && [ ! -L "$dir" ] && [ -f "$dir/.praxis-managed" ] || continue
        if [ "$dir" != "$root/$new" ]; then rm -rf -- "$dir"; fi
    done
}

main() {
    mode='' action='' version='' bin_dir='' plugin='' yes=no dry=no
    data=${XDG_DATA_HOME:-"$HOME/.local/share"}
    root=${PRAXIS_INSTALL_DIR:-"$data/praxis-install"}
    releases=https://github.com/divijg19/Praxis/releases
    while [ "$#" -gt 0 ]; do
        case $1 in
            --help | -h)
                usage; return
                ;;
            --standalone | --plugin | --both | --engine-only)
                [ -z "$mode$action" ] || die "Select one mode or operation"
                mode=${1#--}
                ;;
            --update | --repair | --uninstall)
                [ -z "$mode$action" ] || die "Select one mode or operation"
                action=${1#--}
                ;;
            --bin-dir | --plugin-dir | --data-dir | --version)
                [ -n "${2:-}" ] || die "$1 requires a value"
                case $2 in --*) die "$1 requires a value" ;; esac
                case $1 in
                    --version) version=$2 ;;
                    --data-dir) root=$2 ;;
                    --bin-dir) bin_dir=$2 ;;
                    --plugin-dir) plugin=$2 ;;
                esac
                shift
                ;;
            --yes) yes=yes ;;
            --dry-run) dry=yes ;;
            *) die "Unknown argument: $1 (see --help)" ;;
        esac
        shift
    done
    need realpath
    root=$(absolute "$root")
    progress=$(absolute "$data/praxis")
    case "$root/" in "$progress/"* | //) die "Unsafe installation root" ;; esac
    case "$progress/" in "$root/"*) die "Keep progress outside the installation root" ;; esac
    target_bin=$root/current/praxis
    target_plugin=$root/current
    read_state
    snapshot=$old
    printf '\nPraxis — Vim practice\n\n'
    if [ -z "$action$mode" ] || { [ "$yes" = no ] && [ "$dry" = no ]; }; then
        if [ "$yes" = yes ] || ! (: </dev/tty) 2>/dev/null; then
            die "Choose --standalone, --plugin or --both with --yes for unattended installation"
        fi
    fi
    if [ -z "$action$mode" ]; then
        if [ -n "$old" ]; then manage; else choose; fi
    fi
    if [ -n "$action" ]; then
        [ -n "$old" ] || {
            if [ "$action" = uninstall ]; then
                echo "Nothing installed."; return
            fi
            die "No managed installation"
        }
        mode=$old_mode
    fi
    if [ "$action" = uninstall ]; then
        [ -z "$version$bin_dir$plugin" ] || die "Uninstall uses recorded destinations"
        version=$old_version
    else
        [ "$(uname -s)/$(uname -m)" = Linux/x86_64 ] || die "Supported platform: Linux x86_64"
        for tool in nvim tar sha256sum awk curl; do need "$tool"; done
        nvim_data=$(nvim --clean --headless -u NONE -i NONE -n -c "if !has('nvim-0.13') | cquit | endif" -c "lua io.write(vim.fn.stdpath('data'))" -c 'qa!') || die "Neovim 0.13+ required"
        if [ "$action" = repair ] && [ -z "$version" ]; then version=$old_version; fi
        if [ -z "$version" ]; then need curl; fi
        resolve_version
    fi
    bin=${old_bin:-"${XDG_BIN_HOME:-"$HOME/.local/bin"}/praxis"}
    if [ -n "$bin_dir" ]; then bin=$bin_dir/praxis; fi
    bin=$(absolute "$(dirname "$bin")")/praxis
    plugin=${plugin:-${old_plugin:-"$nvim_data/site/pack/praxis/start/praxis"}}
    plugin=$(absolute "$(dirname "$plugin")")/$(basename "$plugin")
    for dest in "$bin" "$plugin"; do
        case "$dest/" in "$root/"* | "$progress/"* | */../ | */./) die "Unsafe destination: $dest" ;; esac
    done
    [ "$bin" != "$plugin" ] || die "Separate plugin and executable destinations required"
    printf '%s %s (%s)\n  Runtime: %s\n' "${action:-Install}" "$version" "$mode" "$root"
    if has_bin "$mode"; then printf '  Launcher: %s\n' "$bin"; fi
    if has_plugin "$mode"; then printf '  Package: %s\n' "$plugin"; fi
    printf '  Progress preserved: %s\n' "$progress"
    if [ "$dry" = yes ]; then return; fi
    if [ "$yes" = no ]; then
        if [ "$action" = uninstall ]; then
            ask 'Uninstall? [y/N] '
            case $answer in y | Y | yes) ;; *) return 0 ;; esac
        else
            ask 'Proceed? [Y/n] '
            case $answer in '' | y | Y | yes) ;; *) return 0 ;; esac
        fi
    fi
    need flock
    mkdir -p -- "$root"
    exec 9<"$root"
    flock -n 9 || die "Another installation is running"
    read_state
    [ "$snapshot" = "$old" ] || die "Installation changed; run again"
    [ ! -L "$root/versions" ] || die "Unsafe versions directory"
    new='' work='' txn='' added_bin=no added_plugin=no committed=no
    trap cleanup EXIT
    trap 'exit 1' INT HUP TERM
    if [ "$action" = uninstall ]; then
        if has_bin "$old_mode"; then unlink_owned "$old_bin" "$target_bin"; fi
        if has_plugin "$old_mode"; then unlink_owned "$old_plugin" "$target_plugin"; fi
        rm -- "$root/current"
        old=
        prune
        rmdir "$root/versions" "$root" 2>/dev/null || :
        echo "Removed managed components. Progress preserved."
        return
    fi
    if has_bin "$mode"; then check_destination "$bin" "$target_bin"; fi
    if has_plugin "$mode"; then
        check_destination "$plugin" "$target_plugin"
        for other in "$nvim_data"/site/pack/*/start/praxis; do
            if present "$other" && ! owned_link "$other" "$target_plugin"; then die "Existing native plugin: $other"; fi
        done
    fi
    stage
    txn=$(mktemp -d "$root/.stage.XXXXXXXX")
    mkdir -p "$root/versions"
    new=versions/$version.${txn##*.}
    cp -R "$work/$name" "$txn/package"
    PRAXIS_DOC="$txn/package/doc" nvim --clean --headless -u NONE -i NONE -n \
        -c 'lua vim.cmd.helptags(vim.env.PRAXIS_DOC)' -c 'qa!' ||
        die "Could not generate Neovim help tags"
    printf '%s\n' "$version" "$mode" "$bin" "$plugin" >"$txn/package/.praxis-managed"
    mv -T "$txn/package" "$root/$new"
    if has_bin "$mode" && ! present "$bin"; then
        added_bin=yes
        link_component "$bin" "$target_bin"
    fi
    if has_plugin "$mode" && ! present "$plugin"; then
        added_plugin=yes
        link_component "$plugin" "$target_plugin"
    fi
    activate "$new"
    verify_binary "$target_bin"
    if has_bin "$mode"; then verify_binary "$bin"; fi
    if has_plugin "$mode"; then
        PRAXIS_BIN='' PRAXIS_CHECK="$plugin" EXPECTED="$target_bin" nvim --clean --headless -u NONE -i NONE -n \
            -c 'lua vim.opt.runtimepath:prepend(vim.env.PRAXIS_CHECK); vim.cmd("runtime plugin/praxis.lua"); assert(vim.fn.exists(":Praxis")==2); for name in pairs(package.loaded) do assert(name~="praxis" and not name:match("^praxis%."),"eager module: "..name) end; assert(vim.uv.fs_realpath(require("praxis.client").bin())==vim.uv.fs_realpath(vim.env.EXPECTED)); vim.cmd.helptags(vim.env.PRAXIS_CHECK.."/doc"); vim.cmd("help praxis"); assert(vim.fn.expand("%:t")=="praxis.txt"); vim.cmd("qa!")' -c 'cquit 1' ||
            die "Installed plugin could not be verified"
    fi
    committed=yes
    if has_bin "$old_mode" && { ! has_bin "$mode" || [ "$old_bin" != "$bin" ]; }; then unlink_owned "$old_bin" "$target_bin"; fi
    if has_plugin "$old_mode" && { ! has_plugin "$mode" || [ "$old_plugin" != "$plugin" ]; }; then unlink_owned "$old_plugin" "$target_plugin"; fi
    prune
    printf 'Praxis %s ready.\n' "$version"
    if has_bin "$mode"; then
        echo "Terminal: praxis"
        if [ "$(command -v praxis || :)" != "$bin" ]; then printf 'Add %s first on PATH.\n' "$(dirname "$bin")"; fi
    fi
    if has_plugin "$mode"; then echo "Restart Neovim, then run :Praxis"; fi
    if [ "$mode" = engine-only ]; then printf 'Engine: %s\n' "$target_bin"; fi
}

main "$@"
