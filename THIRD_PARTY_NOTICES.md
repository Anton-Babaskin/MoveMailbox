# Third-party components

MoveMailbox is maintained by Anton Babaskin. It is an independent project, not an
official imapsync product or an endorsement by a mail provider.

This inventory explains component boundaries. It is **not** a replacement for
upstream license texts, a complete container software bill of materials, or a
legal determination that every redistribution obligation has been satisfied.

## Migration runtime in the program archives

`scripts/engine.lock` lists every input of the `engine/` folder with its address and
SHA-256; the folder contains that list as `SOURCES.txt` and the texts in `licenses/`.

| Component | Used in | License |
| --- | --- | --- |
| [imapsync 2.314](https://imapsync.lamiral.info/), Gilles Lamiral | all archives; on Windows the author's standalone program | [NO LIMIT PUBLIC LICENSE](https://imapsync.lamiral.info/LICENSE) |
| [Perl 5.44.0](https://www.perl.org/), [relocatable build](https://github.com/skaji/relocatable-perl) | macOS, Linux | Artistic License 1.0 or GPL 1+; distributed here under the Artistic License |
| [OpenSSL 3.5.10](https://www.openssl.org/), linked into Net::SSLeay | macOS, Linux | Apache License 2.0 |
| [Mozilla::CA](https://metacpan.org/dist/Mozilla-CA), certificate authority list | macOS, Linux | MPL 2.0 |
| Other CPAN modules in `engine.lock` | macOS, Linux | Perl terms or the text in `licenses/` |

The Windows program also contains a Perl runtime, OpenSSL and modules, packed by the
author of imapsync. Its exact list is not published with it.

## Migration runtime in Docker

**imapsync 2.319** is licensed under the same terms. The Dockerfile pins
`gilleslamiral/imapsync:2.319` to digest
`sha256:161336e1a6db587bc42ea1126cfc9b6afa67ea92b408ea4c4454f7f771561aa4`.
The image includes the upstream runtime and its dependencies: review the exact image,
Perl dependencies and OS packages before redistribution. Do not treat it as NLPL.

## Go dependencies

Versions are pinned in [go.mod](go.mod) and `go.sum`. Direct ones are
[go-imap](https://github.com/emersion/go-imap) (MIT) and
[modernc SQLite](https://modernc.org/sqlite) (BSD-3-Clause). Packaging copies the licence
files of every module compiled into the program to `docs/licenses/` of the archive and
fails if a module has none.

## Website fonts

Unmodified WOFF2 subsets served by Google Fonts, stored in `web/fonts/` and
shipped with the website and the embedded interface under the SIL Open Font
License 1.1. The license texts are published with the site under `/licenses/`.

| Font | Google Fonts version | License text |
| --- | --- | --- |
| Manrope | v23 | [OFL](web/public/licenses/OFL-manrope.txt) |
| JetBrains Mono | v24 | [OFL](web/public/licenses/OFL-jetbrains-mono.txt) |
| Instrument Serif Italic | v5 | [OFL](web/public/licenses/OFL-instrument-serif.txt) |

## External operator tools

The backup workflow uses **age 1.3.2** ([source](https://github.com/FiloSottile/age/tree/v1.3.2)),
installed separately. age is not an application Go dependency or a bundled native
executable. The operator scripts also require Python 3.11+ on Linux/WSL.

## Repository artwork

The banner and architecture drawing in `docs/assets/` are original MoveMailbox
SVG assets. They are diagrams, not screenshots, benchmark results or independent
security certifications. Brand names and upstream logos remain with their owners.

## Release checklist

- Resolve the MoveMailbox licensing choice in [docs/LICENSING.md](docs/LICENSING.md).
- Review exact source, compiled modules and image contents, not only direct dependencies.
- Include required upstream copyright/license texts with redistributed artifacts.
- Revisit this inventory whenever dependency versions or packaging change.
