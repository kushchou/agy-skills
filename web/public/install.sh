#!/usr/bin/env bash
# Checksum-verified release installer for agy-skills (https://agy-skills.sh).
# Usage:
#   curl -fsSL https://agy-skills.sh/install.sh | bash
#   curl -fsSL https://agy-skills.sh/install.sh | bash -s -- --dry-run
set -euo pipefail

REPO="kushchou/agy-skills"
INSTALL_DIR="${AGY_SKILLS_INSTALL_DIR:-$HOME/.local/bin}"
VERSION=""
DRY_RUN=false

usage() {
  cat <<'EOF'
agy-skills release installer

Options:
  --version <tag>   Install a specific release tag (e.g. v0.2.0). Defaults to latest.
  --dir <path>      Destination directory (default: ~/.local/bin).
  --dry-run         Print resolved platform, release URLs, and target path without downloading.
  -h, --help        Show this help message.
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --version)
      [ $# -ge 2 ] || { echo "Error: --version requires an argument" >&2; exit 2; }
      VERSION="$2"
      shift 2
      ;;
    --dir)
      [ $# -ge 2 ] || { echo "Error: --dir requires an argument" >&2; exit 2; }
      INSTALL_DIR="$2"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=true
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Error: unknown option '$1'" >&2
      usage >&2
      exit 2
      ;;
  esac
done

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux)  echo "linux" ;;
    *)
      echo "Error: unsupported OS '$(uname -s)' (supported: darwin, linux)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "Error: unsupported architecture '$(uname -m)' (supported: amd64, arm64)" >&2
      exit 1
      ;;
  esac
}

sha256_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    echo "Error: neither shasum nor sha256sum is available for SHA-256 verification." >&2
    exit 1
  fi
}

resolve_latest_tag() {
  local api_url="https://api.github.com/repos/${REPO}/releases/latest"
  local tag
  tag="$(curl -fsSL "$api_url" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  if [ -z "$tag" ]; then
    echo "Error: could not resolve latest release tag from ${api_url}" >&2
    echo "Tip: if no release has been published yet, install via: go install github.com/${REPO}/cmd/agy-skills@latest" >&2
    exit 1
  fi
  echo "$tag"
}

OS="$(detect_os)"
ARCH="$(detect_arch)"

if [ -n "$VERSION" ]; then
  TAG="v${VERSION#v}"
else
  TAG="$(resolve_latest_tag)"
fi

ARCHIVE="agy-skills_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"
ARCHIVE_URL="${BASE_URL}/${ARCHIVE}"
CHECKSUM_URL="${BASE_URL}/checksums.txt"
TARGET_BIN="${INSTALL_DIR}/agy-skills"

if [ "$DRY_RUN" = true ]; then
  cat <<EOF
[dry-run] agy-skills installer
  Platform:     ${OS}/${ARCH}
  Release tag:  ${TAG}
  Archive URL:  ${ARCHIVE_URL}
  Checksum URL: ${CHECKSUM_URL}
  Destination:  ${TARGET_BIN}
EOF
  exit 0
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading ${ARCHIVE} (${TAG})..."
curl -fsSL -o "${TMP_DIR}/${ARCHIVE}" "${ARCHIVE_URL}"
curl -fsSL -o "${TMP_DIR}/checksums.txt" "${CHECKSUM_URL}"

EXPECTED_SHA="$(awk -v file="$ARCHIVE" '$2 == file || $2 == "*" file {print $1; exit}' "${TMP_DIR}/checksums.txt")"
if [ -z "$EXPECTED_SHA" ]; then
  echo "Error: checksum entry for ${ARCHIVE} not found in checksums.txt" >&2
  exit 1
fi

ACTUAL_SHA="$(sha256_file "${TMP_DIR}/${ARCHIVE}")"
if [ "$ACTUAL_SHA" != "$EXPECTED_SHA" ]; then
  echo "Error: SHA-256 mismatch for ${ARCHIVE}!" >&2
  echo "  expected: ${EXPECTED_SHA}" >&2
  echo "  actual:   ${ACTUAL_SHA}" >&2
  exit 1
fi

echo "Verified SHA-256: ${ACTUAL_SHA}"

tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "${TMP_DIR}"
if [ ! -f "${TMP_DIR}/agy-skills" ]; then
  echo "Error: extracted archive did not contain 'agy-skills' binary" >&2
  exit 1
fi

mkdir -p "${INSTALL_DIR}"
chmod 0755 "${TMP_DIR}/agy-skills"
mv -f "${TMP_DIR}/agy-skills" "${TARGET_BIN}"

echo "Installed: ${TARGET_BIN}"
"${TARGET_BIN}" --version

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo "Note: add ${INSTALL_DIR} to your PATH to run 'agy-skills' directly."
    ;;
esac
