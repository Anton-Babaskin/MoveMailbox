#!/usr/bin/env bash
# Assemble a self-contained imapsync for the current machine. macOS and Linux
# build it from source; Windows takes the author's standalone program.
# Usage: scripts/build-engine.sh OUTPUT_DIRECTORY   (must not exist)
# macOS and Linux need a C compiler and make. Every download is checked against engine.lock.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
output="${1:?output directory required}"
test ! -e "${output}"
mkdir -p "${output}"
output="$(cd "${output}" && pwd)"

case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; MINGW*|MSYS*) os=windows ;; *) echo 'unsupported system' >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo 'unsupported processor' >&2; exit 1 ;; esac
jobs="$(getconf _NPROCESSORS_ONLN)"
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }

# Unpack one locked archive into a new directory, dropping its top level.
fetch() {
  local name="$1" directory="$2" url hash
  read -r url hash < <(awk -v name="${name}" '$1 == name { print $2, $3 }' "${root}/scripts/engine.lock")
  curl --fail --silent --show-error --location --retry 5 --output "${work}/download" "${url}"
  if [[ "$(sha256 "${work}/download")" != "${hash}" ]]; then echo "checksum mismatch: ${name}" >&2; exit 1; fi
  mkdir -p "${directory}"
  tar -xzf "${work}/download" -C "${directory}" --strip-components=1
}

if [[ "${os}" == windows ]]; then
  read -r url hash < <(awk '$1 == "imapsync-windows" { print $2, $3 }' "${root}/scripts/engine.lock")
  curl --fail --silent --show-error --location --retry 5 --output "${work}/imapsync.zip" "${url}"
  if [[ "$(sha256 "${work}/imapsync.zip")" != "${hash}" ]]; then echo 'checksum mismatch: imapsync-windows' >&2; exit 1; fi
  # Git Bash has no unzip; the tar shipped with Windows reads ZIP archives.
  (cd "${work}" && "$(cygpath -u "${SYSTEMROOT}")/System32/tar.exe" -xf imapsync.zip)
  cp "${work}/imapsync_2.314/imapsync.exe" "${output}/imapsync.exe"
  cp "${root}/scripts/engine.lock" "${output}/SOURCES.txt"
  fetch imapsync "${work}/source"
  mkdir "${output}/licenses"
  cp "${work}/source/LICENSE" "${output}/licenses/imapsync.txt"
  version="$("${output}/imapsync.exe" --version | tr -d '\r')"
  [[ "${version}" == 2.314 ]] || { echo "unexpected version: ${version}" >&2; exit 1; }
  echo "imapsync ${version} for windows/${arch}: $(du -sh "${output}" | cut -f1)"
  exit 0
fi

fetch "perl-${os}-${arch}" "${output}/perl"
perl="${output}/perl/bin/perl"
unset PERL5LIB PERL5OPT PERL_MM_OPT PERL_MB_OPT PERL_LOCAL_LIB_ROOT
export PERL_MM_USE_DEFAULT=1 NONINTERACTIVE_TESTING=1

# OpenSSL is linked statically into Net::SSLeay: the user's system may have none.
fetch openssl "${work}/openssl"
(cd "${work}/openssl" && "${perl}" ./Configure no-shared no-tests no-docs --prefix="${work}/ssl" --openssldir=/nonexistent/movemailbox-ssl --libdir=lib \
  && make -j"${jobs}" && make install_sw) > "${work}/openssl.log" 2>&1 || { tail -40 "${work}/openssl.log" >&2; exit 1; }

licenses="${output}/licenses"
mkdir -p "${licenses}"
cp "${work}/openssl/LICENSE.txt" "${licenses}/OpenSSL.txt"
while read -r name _; do
  [[ "${name}" == module:* ]] || continue
  module="${name#module:}"
  source="${work}/${module//::/-}"
  fetch "${name}" "${source}"
  (cd "${source}" && export OPENSSL_PREFIX="${work}/ssl" && if [[ -f Makefile.PL ]]; then
      "${perl}" Makefile.PL INSTALLDIRS=site && make && make install
    else
      "${perl}" Build.PL --installdirs site && "${perl}" Build && "${perl}" Build install
    fi) \
    > "${work}/module.log" 2>&1 < /dev/null || { echo "failed: ${module}" >&2; tail -40 "${work}/module.log" >&2; exit 1; }
  for file in LICENSE LICENCE COPYING README README.md; do
    if [[ -f "${source}/${file}" ]]; then cp "${source}/${file}" "${licenses}/${module//::/-}-${file}"; fi
  done
done < "${root}/scripts/engine.lock"

fetch imapsync "${work}/imapsync"
cp "${work}/imapsync/imapsync" "${output}/imapsync.pl"
cp "${work}/imapsync/LICENSE" "${licenses}/imapsync.txt"
cp "${root}/scripts/engine.lock" "${output}/SOURCES.txt"
"${perl}" -MPod::Text -e 'Pod::Text->new->parse_from_file(@ARGV)' "$(find "${output}/perl/lib" -name perlartistic.pod | head -1)" "${licenses}/Perl-Artistic.txt"

# Remove what a run never needs; nothing here is loaded by imapsync.
find "${output}/perl/bin" -type f ! -name perl -delete
find "${output}/perl" \( -name '*.pod' -o -name '*.a' -o -name '*.h' -o -name '.packlist' -o -name 'perllocal.pod' \) -type f -delete
find "${output}/perl" -type d \( -name man -o -name unicore-tests \) -prune -exec rm -rf {} +
find "${output}/perl" -type d -empty -delete

cat > "${output}/imapsync" <<'LAUNCHER'
#!/bin/sh
# Runs the bundled imapsync with the bundled Perl only.
directory=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd) || exit 1
unset PERL5LIB PERL5OPT PERL5DB PERLLIB
# imapsync asks the system for memory and processor counts through these tools.
PATH="${PATH:-/usr/bin:/bin}:/usr/sbin:/sbin"
export PATH
exec "$directory/perl/bin/perl" "$directory/imapsync.pl" "$@"
LAUNCHER
chmod 755 "${output}/imapsync"

# The result must work from another path, without the caller's environment.
probe="${work}/пробный каталог"
cp -R "${output}" "${probe}"
version="$(cd / && env -i PATH=/usr/bin:/bin HOME="${work}" "${probe}/imapsync" --version)"
[[ "${version}" == 2.314 ]] || { echo "unexpected version: ${version}" >&2; exit 1; }
env -i "${probe}/perl/bin/perl" -MIO::Socket::SSL -e 'my %ca = IO::Socket::SSL::default_ca(); die "no CA bundle\n" unless $ca{SSL_ca_file} && -s $ca{SSL_ca_file}; print Net::SSLeay::SSLeay_version(), "\n"'
echo "imapsync ${version} for ${os}/${arch}: $(du -sh "${output}" | cut -f1)"
