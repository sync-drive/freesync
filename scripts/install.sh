#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'HELP'
Usage: bash install.sh [--binary FILE] [--install-only]

On macOS and Linux, downloads and verifies the latest FreeSync release
for your CPU and installs to ~/.local/bin. Requires curl and either
shasum or sha256sum for downloads.
To install a trusted local build, pass --binary FILE or put a binary
named freesync-macos, freesync-linux, or freesync beside this script.
The binary must include the dashboard and native mount support.
On Windows, run from Git Bash with install.ps1 and a Windows binary
beside this script, or run install.ps1 directly in PowerShell.
Starts the setup dashboard by default.
Run as your regular user.
HELP
}

fail() { printf 'FreeSync: %s\n' "$*" >&2; exit 1; }

binary=
install_only=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    --binary)
      [[ $# -ge 2 && -n "$2" ]] || fail 'Pass a binary path after --binary.'
      binary=$2
      shift 2
      ;;
    --install-only) install_only=true; shift ;;
    -h|--help) usage; exit 0 ;;
    *) fail "Unknown option: $1. Run bash install.sh --help." ;;
  esac
done

[[ "$EUID" -ne 0 ]] || fail 'Run this script as your regular user, without sudo.'

case "$(uname -s)" in
  Darwin) platform=macos ;;
  Linux) platform=linux ;;
  MINGW*|MSYS*|CYGWIN*)
    command -v powershell.exe >/dev/null 2>&1 || fail 'Windows PowerShell is required.'
    command -v cygpath >/dev/null 2>&1 || fail 'cygpath is required to pass Windows paths.'
    [[ -n "${BASH_SOURCE[0]:-}" ]] || fail 'On Windows, download the release bundle and run install.ps1 in PowerShell.'
    script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
    [[ -f "$script_dir/install.ps1" ]] || fail 'Put install.ps1 beside install.sh.'
    windows_args=(-NoProfile -File "$(cygpath -aw "$script_dir/install.ps1")")
    if [[ -n "$binary" ]]; then windows_args+=(-Binary "$(cygpath -aw "$binary")"); fi
    if $install_only; then windows_args+=(-InstallOnly); fi
    exec powershell.exe "${windows_args[@]}"
    ;;
  *) fail 'Supported systems are macOS, Linux, and Windows via Git Bash.' ;;
esac

if [[ -z "$binary" && -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
  if [[ -f "$script_dir/freesync-$platform" ]]; then
    binary="$script_dir/freesync-$platform"
  elif [[ -f "$script_dir/freesync" ]]; then
    binary="$script_dir/freesync"
  fi
fi

work_dir=
dashboard_pid=
staged_binary=
cleanup() {
  if [[ -n "$dashboard_pid" ]]; then
    kill -TERM "$dashboard_pid" 2>/dev/null || true
    wait "$dashboard_pid" 2>/dev/null || true
  fi
  if [[ -n "$staged_binary" ]]; then rm -f "$staged_binary"; fi
  if [[ -n "$work_dir" ]]; then rm -rf "$work_dir"; fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if [[ -z "$binary" ]]; then
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) fail 'Release downloads support x86-64 and ARM64. Pass --binary FILE to install a compatible local build.' ;;
  esac
  command -v curl >/dev/null 2>&1 || fail 'curl is required to download FreeSync.'
  if command -v sha256sum >/dev/null 2>&1; then
    checksum_command=(sha256sum)
  elif command -v shasum >/dev/null 2>&1; then
    checksum_command=(shasum -a 256)
  else
    fail 'Install sha256sum or shasum to verify the download.'
  fi

  asset="freesync-$platform-$arch"
  release_url=https://github.com/sync-drive/freesync/releases/latest/download
  work_dir=$(mktemp -d)
  binary="$work_dir/$asset"
  curl -fsSL --proto '=https' --proto-redir '=https' -o "$binary.sha256" "$release_url/$asset.sha256" ||
    fail "Could not download the checksum for $asset. Check whether the latest release supports this platform."
  expected=$(awk 'NR == 1 { print tolower($1) }' "$binary.sha256")
  [[ "$expected" =~ ^[0-9a-f]{64}$ ]] || fail "Invalid SHA-256 checksum for $asset."
  curl -fsSL --proto '=https' --proto-redir '=https' -o "$binary" "$release_url/$asset" ||
    fail "Could not download $asset from the latest FreeSync release."
  actual=$("${checksum_command[@]}" < "$binary")
  [[ "${actual%% *}" == "$expected" ]] || fail "SHA-256 checksum mismatch for $asset."
fi

[[ -f "$binary" && -r "$binary" ]] || fail "Cannot read $binary. Pass a readable FreeSync binary with --binary FILE."
case "$binary" in /*) ;; *) binary="$PWD/$binary" ;; esac
bin_dir="$HOME/.local/bin"
mkdir -p "$bin_dir"
staged_binary=$(mktemp "$bin_dir/.freesync.XXXXXX")
install -m 0755 "$binary" "$staged_binary"
"$staged_binary" ui --help >/dev/null 2>&1 || fail 'This binary could not run. Check its OS, CPU architecture and mount runtime.'
mv -f "$staged_binary" "$bin_dir/freesync"
staged_binary=
printf 'Installed FreeSync at %s\n' "$bin_dir/freesync"
printf 'To launch later: "%s" ui\n' "$bin_dir/freesync"
if [[ ":$PATH:" != *":$bin_dir:"* ]]; then
  printf 'Add %s to PATH to run freesync by name.\n' "$bin_dir"
fi
if $install_only; then exit 0; fi

if [[ "$platform" == macos && ! -d /Library/Filesystems/macfuse.fs ]]; then
  printf 'Mounting requires macFUSE. Install it from https://macfuse.io/ before mounting.\n' >&2
elif [[ "$platform" == linux && ( ! -c /dev/fuse || ! -r /dev/fuse || ! -w /dev/fuse ) ]]; then
  printf 'Mounting requires FUSE 3 and read/write access to /dev/fuse.\n' >&2
fi

if [[ -z "$work_dir" ]]; then work_dir=$(mktemp -d); fi
log_file="$work_dir/dashboard.log"
"$bin_dir/freesync" ui --port 0 >"$log_file" 2>&1 &
dashboard_pid=$!
dashboard_url=
for ((attempt=0; attempt<100; attempt++)); do
  dashboard_url=$(sed -nE 's/^[Ff]ree[Ss]ync dashboard at (http:\/\/127\.0\.0\.1:[0-9]+)[[:space:]]*$/\1/p' "$log_file")
  if [[ -n "$dashboard_url" ]]; then break; fi
  if ! kill -0 "$dashboard_pid" 2>/dev/null; then break; fi
  sleep 0.1
done
if [[ -z "$dashboard_url" ]]; then
  cat "$log_file" >&2
  fail 'The dashboard did not start. Check the output above.'
fi

printf 'Open %s to connect and mount your drive. Keep this window open. Press Ctrl+C to stop.\n' "$dashboard_url"
if [[ "$platform" == macos ]]; then
  open "$dashboard_url" || true
elif command -v xdg-open >/dev/null 2>&1 && [[ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]]; then
  xdg-open "$dashboard_url" >/dev/null 2>&1 &
fi
if wait "$dashboard_pid"; then
  dashboard_pid=
else
  dashboard_pid=
  cat "$log_file" >&2
  fail 'The dashboard exited with an error.'
fi
