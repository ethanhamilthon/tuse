#!/bin/sh
set -eu

repo=${1:?Usage: sh install.sh OWNER/REPO [TAG]}
base="https://github.com/$repo/releases"
if [ "$#" -gt 1 ]; then
    base="$base/download/$2"
else
    base="$base/latest/download"
fi

case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) echo 'Unsupported operating system' >&2; exit 1 ;;
esac
case $(uname -m) in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) echo 'Unsupported architecture' >&2; exit 1 ;;
esac

asset="tuse-$os-$arch"
bin=${TUSE_INSTALL_DIR:-"$HOME/.local/bin"}
mkdir -p "$bin"
tmp=$(mktemp -d "$bin/.tuse.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$base/$asset" -o "$tmp/$asset"
curl -fsSL "$base/$asset.sha256" -o "$tmp/$asset.sha256"
(
    cd "$tmp"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$asset" > actual
    else
        shasum -a 256 "$asset" > actual
    fi
    if ! cmp -s actual "$asset.sha256"; then
        echo "Checksum mismatch for $asset" >&2
        exit 1
    fi
)
chmod 755 "$tmp/$asset"
mv -f "$tmp/$asset" "$bin/tuse"
printf 'Installed %s/tuse\n' "$bin"
