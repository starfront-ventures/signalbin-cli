#!/bin/sh
# Installs the latest (or a pinned) signalbin-cli release for this platform.
#
#   curl -fsSL https://raw.githubusercontent.com/starfront-ventures/signalbin-cli/main/install.sh | sh
#
# Env overrides:
#   SIGNALBIN_VERSION      - install a specific tag (e.g. "v0.1.0") instead of the latest
#   SIGNALBIN_INSTALL_DIR  - install directory (default: /usr/local/bin, falling back to
#                            ~/.local/bin if that isn't writable and sudo isn't available)
set -eu

REPO="starfront-ventures/signalbin-cli"

fail() {
  echo "error: $1" >&2
  exit 1
}

need() {
  command -v "$1" >/dev/null 2>&1 || fail "'$1' is required but not found on PATH"
}

need curl

os="$(uname -s)"
case "$os" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *) fail "unsupported OS: $os (Windows users: download from https://github.com/$REPO/releases)" ;;
esac

arch="$(uname -m)"
case "$arch" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) fail "unsupported architecture: $arch" ;;
esac

version="${SIGNALBIN_VERSION:-}"
if [ -z "$version" ]; then
  # Read the full response before grepping it - piping straight into
  # `grep -m1` lets grep close the pipe as soon as it matches, which races
  # curl into a "Failed writing body" error even though the match was
  # already captured successfully.
  latest_release="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest")"
  version="$(echo "$latest_release" | grep -m1 '"tag_name"' | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/')"
  [ -n "$version" ] || fail "could not determine the latest release version"
fi

archive="signalbin_${os}_${arch}.tar.gz"
base_url="https://github.com/$REPO/releases/download/$version"

workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT

echo "Downloading signalbin $version for $os/$arch ..."
curl -fsSL -o "$workdir/$archive" "$base_url/$archive" || fail "download failed: $base_url/$archive (does this release publish a $os/$arch build?)"
curl -fsSL -o "$workdir/checksums.txt" "$base_url/checksums.txt" || fail "download failed: $base_url/checksums.txt"

cd "$workdir"
expected="$(grep " $archive\$" checksums.txt | awk '{print $1}')"
[ -n "$expected" ] || fail "no checksum entry found for $archive"
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$archive" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$archive" | awk '{print $1}')"
else
  fail "need sha256sum or shasum to verify the download"
fi
[ "$expected" = "$actual" ] || fail "checksum mismatch for $archive (expected $expected, got $actual)"

tar -xzf "$archive"
[ -f signalbin ] || fail "signalbin binary not found in $archive"
chmod +x signalbin

install_dir="${SIGNALBIN_INSTALL_DIR:-/usr/local/bin}"
if [ ! -d "$install_dir" ] || [ ! -w "$install_dir" ]; then
  if [ "$(id -u)" != "0" ] && command -v sudo >/dev/null 2>&1; then
    echo "Installing to $install_dir (requires sudo) ..."
    sudo mkdir -p "$install_dir"
    sudo mv signalbin "$install_dir/signalbin"
    echo "Installed $($install_dir/signalbin --version 2>/dev/null || echo signalbin) to $install_dir/signalbin"
    exit 0
  fi
  install_dir="$HOME/.local/bin"
  mkdir -p "$install_dir"
  echo "$SIGNALBIN_INSTALL_DIR / /usr/local/bin isn't writable - installing to $install_dir instead."
fi

mv signalbin "$install_dir/signalbin"
echo "Installed to $install_dir/signalbin"
case ":$PATH:" in
  *":$install_dir:"*) ;;
  *) echo "Note: $install_dir isn't on your PATH. Add it, e.g. export PATH=\"$install_dir:\$PATH\"" ;;
esac
"$install_dir/signalbin" --version
