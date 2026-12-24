#!/usr/bin/env bash
# Build the release archive for the machine this runs on.
# Needs RELEASE_TAG, GITHUB_SHA and ENGINE_DIR made by scripts/build-engine.sh.
# Call after npm run export from web/. The archive is written to dist/.
set -euo pipefail

: "${RELEASE_TAG:?release tag required}" "${GITHUB_SHA:?full source commit required}"
[[ "${RELEASE_TAG}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]
[[ "${GITHUB_SHA}" =~ ^[0-9a-f]{40}$ ]]
if [[ "${RELEASE_TAG}" != *-* && ! -f LICENSE ]]; then
  echo 'Stable release requires an owner-approved LICENSE; use an explicit prerelease tag.' >&2
  exit 1
fi
: "${ENGINE_DIR:?engine directory required}"
test -f internal/web/out/index.html
test -d internal/web/out/_next/static
test -s "${ENGINE_DIR}/SOURCES.txt"
cmp "${ENGINE_DIR}/SOURCES.txt" scripts/engine.lock
# Fail rather than mix fresh artifacts with an older/user-owned output directory.
test ! -e dist
test ! -L dist
mkdir dist

goos="$(go env GOHOSTOS)"
goarch="$(go env GOHOSTARCH)"
flags="-s -w -X github.com/Anton-Babaskin/MoveMailbox/internal/api.Version=${RELEASE_TAG#v}"
suffix=""
if [[ "${goos}" == windows ]]; then
  suffix=".exe"
  # Started with a double click, so no black console window.
  flags+=" -H=windowsgui"
fi
build="$(mktemp -d)"
trap 'rm -rf "${build}"' EXIT
GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="${flags}" \
  -o "${build}/movemailbox${suffix}" ./cmd/mailbox-migrator
# The Windows image has "python" only; elsewhere it may be missing or old.
python=python3
if [[ "${goos}" == windows ]]; then python=python; fi
PYTHONUTF8=1 "${python}" scripts/package-release.py --tag "${RELEASE_TAG}" --commit "${GITHUB_SHA}" --target "${goos}/${goarch}" \
  --binary "${build}/movemailbox${suffix}" --engine "${ENGINE_DIR}" --output dist
ls -l dist
