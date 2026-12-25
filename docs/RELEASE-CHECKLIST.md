# Release candidate acceptance

The current release scope is the local utility and single-VM, invite-only hosted
pilot. Paid accounts, payment entitlements and public self-service are separate
stages, not implied by a release-candidate tag. Website source and SEO stay with
Claude; this process builds that source without redesigning it.

## Immutable artifacts

1. Start from a reviewed commit in `main` with successful CI for that exact SHA.
2. `.github/workflows/release.yml` runs Go/race/vet/vulnerability and Python checks and
   the API/worker crash drill, and calls `native.yml` for the archives.
3. `native.yml` exports the interface once and builds each archive on its own system:
   the engine from the inputs pinned in `scripts/engine.lock`, the program and the
   package. The macOS bundle gets an ad-hoc seal, not an Apple identity.
4. Each archive contains `README.txt` for people, and `docs/` with `BUILD-INFO.txt`
   (tag, full commit, target), `BUILD-DEPENDENCIES.txt`, security and licensing
   information and the licences of every compiled module. The engine has its own
   `licenses/` and `SOURCES.txt`. Stable tags are blocked until `LICENSE` exists.
5. Clean Windows x64, macOS Apple silicon and Intel, Linux x64 and ARM64 machines take
   the archives that would be published, check all five and their SHA-256, and unpack
   their own into a folder with a space and Cyrillic letters. There the program is
   started like a double click, reports a ready engine and quits from its page. A
   simulation must be refused.
6. On each of them the unpacked program copies mail between two disposable in-memory
   IMAP servers: contents, flags and dates, a repeat without duplicates, cancellation,
   a killed program, recovery of history and no passwords in files.
7. Publication depends on all of these jobs.

The workflow's manual `candidate_tag` input validates and retains artifacts for
seven days **without publishing a tag/release**. Push an approved tag to publish after
the same gates. Do not overwrite an existing tag or publish failed/unverified artifacts.
`scripts/build-release.sh` intentionally refuses an existing `dist` directory.

After a stable release run the **Website Pages** workflow on `main`: the site takes the
new files only when it is built again. It downloads all five, compares sizes and
SHA-256, and stops without publishing if anything differs. Then open the download page
and check one link by hand.

## What these checks do not prove

- The archives are unsigned. CI does not see the warnings of SmartScreen and Gatekeeper:
  check a real browser download by hand on Windows and macOS before a stable release.
- The disposable servers use plain IMAP on loopback. TLS verification is tested
  separately with the Docker engine, and real providers have their own quirks.
- Checksums detect a difference from the published archive, not a publisher signature.
- Start from a Linux file manager depends on the desktop and is not tested.

## Staging promotion

Build a Docker image from the same reviewed commit and version. Keep the old
immutable image on the VM. Use the dedicated transactional updater after it
confirms no active API/worker jobs; it snapshots the metadata pair and rolls back
both image and pair if readiness fails. This is a deployment safeguard, not the
deferred off-site backup project. Do not alter the owner-managed host routing or
VPN, or recreate Compose with a different project name.
The shared read-only drained preflight now runs before service stop, so existing
active work rejects the update without interruption. It is not an atomic
admission lock: use an exclusive closed-pilot maintenance window; do not apply
this operator workflow to a publicly admitting service without freezing ingress.

After promotion check image IDs, `/api/health`, `/api/ready`, the trusted HTTPS
invitation gate, and one explicitly authorized disposable-mail fixture including
repeat without duplicates. Report deployed version separately from published
native version. Reference [pilot evidence](PILOT.md) and the latest
[handoff](HANDOFF.md); do not reinterpret older provider tests as a fresh run.

## Before a stable/public launch

- Unsigned artifact warnings remain explicit.
- Native real-migration acceptance passes on every advertised platform.
- Configure automatic HTTPS renewal and verify it; a manual DNS certificate is
  not unattended renewal. Confirm operational alerts have an owner.
- Finish the invited-user acceptance with the same-origin UI/API deployment.
  Account/payment access and broader provider coverage have their own gates in
  the [roadmap](ROADMAP.md), not mandatory infrastructure for the local program.
