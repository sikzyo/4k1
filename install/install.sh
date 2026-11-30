#!/bin/bash

set -e

owner="sikzyo"
repo="4k1"

os=$(uname -s)
arch=$(uname -m)

case "$os/$arch" in
Darwin/arm64)
  target="darwin-arm64"
  ;;
Linux/x86_64)
  target="linux-amd64"
  ;;
*)
  echo "4k1: Plataforma no admitida"
  exit 1
  ;;
esac

bin="4k1-${target}"
release_url="https://github.com/${owner}/${repo}/releases/latest/download/${bin}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

curl -fsSL "${release_url}" -o "${tmp}/${bin}"
chmod u+x "${tmp}/${bin}"

"${tmp}/${bin}"
