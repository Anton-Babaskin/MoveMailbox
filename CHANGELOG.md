# Changelog

Release notes describe shipped behavior, not a production-readiness guarantee.
Preview tags are immutable and are not silently promoted to stable.

## Unreleased

## v1.0.0

- MoveMailbox has a license: free to use at home and at work, all other rights reserved.
- The website offers direct downloads of the published archives instead of a form that
  could not work there. It checks sizes and SHA-256 of all five files while building.
- Archives for Windows, macOS and Linux include imapsync and start with a double click,
  without a console or anything to install. On macOS it is `MoveMailbox.app`. The page
  has a button that quits the program and asks first if a transfer is running.
- The simulated mode is gone from the program and the Docker image. `--demo` is refused,
  and a leftover `MOVEMAILBOX_DEMO=true` stops the start instead of moving real mail.
- A new tab of the local program shows the running or the latest transfer.
- Local launch never opens a running demo for a real migration or the reverse, and
  refuses an unknown mode. imapsync is checked for presence and version (2.314 or
  newer) before the browser opens, and health reports the engine as available only
  after such a check. One history file is used by one running copy: a second
  start waits for it and opens it.
- Website fonts are stored in the repository, so website and Docker builds no
  longer download them from Google. The font files themselves are unchanged.
- Password redaction joins overlapping matches, including a password that overlaps
  itself, so no fragment stays in migration logs next to a mask. Worker messages
  are no longer cut in the middle of a UTF-8 character.
- Accepting a job no longer holds the shared job lock while the worker stores its
  credentials, so a slow worker does not delay other visitors at that point.
  Credentials staged by an unsuccessful request are removed from the worker.
- Public target policy rejects IPv6 forms that can embed an internal IPv4
  address (NAT64, 6to4, Teredo, IPv4-compatible), zoned addresses, `0.0.0.0/8`
  and other special-purpose ranges. Environments that depend on DNS64/NAT64
  are not supported in public mode.
- The page checks the migration engine before asking for passwords: without a
  working imapsync the fields stay closed, with a reason and a repeat check. Cloud
  terms are hidden in the local program. Simulated jobs are always marked as such.
- Strict mirror consent covers one run of exactly the confirmed plan: mailboxes,
  folders, subfolder and mode are shown before confirming and checked again before
  sending. Any change or a repeated run needs a new confirmation.
- Build toolchain updated to Go 1.27.5: fixes five reachable standard-library
  advisories reported by govulncheck for 1.27.3. No application code changes.
- Unexpected job manager errors return HTTP 500 `internal.error` with a fixed text
  instead of 400 with internal details. Known error codes are unchanged.
- Closing the application or a failure without a result keeps the last observed
  message and byte counters in history instead of resetting them to zero.

## v0.5.0-rc.2 — 2026-10-23

- October launch audit: security-patched Go 1.27.3 and refreshed dependencies;
  browser cancellation sends valid JSON; mirror consent resets on endpoint
  selections; portable Windows static/CSP build and current download index.

- Private staging monitor: bounded disk/inode, authenticated readiness, queue,
  failure and credential-cleanup checks; installed/served TLS expiry checks;
  redacted local alerts with deduplication and recovery, without new listeners.
- Docker lab launcher selects an unused subnet rather than randomly colliding
  with retained stopped labs; ENOSPC setup errors expose only operation labels.

- Staging updater rejects active jobs/envelopes before service stop; pilot
  authority preflight reads nested API snapshot status correctly.

## v0.5.0-rc.1 — 2026-09-30

- Native packages now export/embed the current interface before compiling;
  avoid a homepage 404 when releasing from the integrated UI source.
- Publication waits for packaged Windows/Linux native launch, assets/CSP,
  demo completion and SQLite restart checks; all five archives are validated.
- Executable build/dependency inventory and manual candidate-only release gate.
- Stable release packaging requires an owner-approved project LICENSE.
- SQLite updated to 1.59.0 with green backend CI.
- Candidate deployed to closed staging; trusted HTTPS, real synthetic attachment,
  flags/date/source integrity, zero-copy repeat and terminal cleanup verified.

[Release](https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.5.0-rc.1)
· [Acceptance limits](docs/RELEASE-CHECKLIST.md)

### Earlier repository improvements

- New repository presentation, original SVG artwork and English/Russian overviews.
- Separate setup/configuration reference and documentation directory.
- Contribution/support guides, structured issue forms and a PR checklist.
- Local documentation link and SVG safety checks.

## v0.4.0-preview — 2026-09-10

- Authenticated worker readiness: stale internal tokens fail closed.
- Coordinated key/token rotation drill with a drained-queue guard.
- Encrypted metadata archive, atomic object commit and validated no-overwrite restore.
- Corrupt, incomplete and unsafe archive rejection tests.
- Real IMAP ENOSPC finalization tests, with and without worker restart.
- Windows amd64, Linux amd64/arm64 and macOS amd64/arm64 preview archives.
- Portable development instructions and two-computer handoff.

[Release](https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.4.0-preview)
· [Detailed notes](docs/releases/v0.4.0-preview.md)
· [Integrated PR #9](https://github.com/Anton-Babaskin/MoveMailbox/pull/9)

Native archives do not bundle imapsync and are unsigned. The off-site object-store
drill uses a local directory model; actual VPS/provider restore is still pending.

### Security

- Require certificate-chain and peer-name verification in imapsync for both
  mailboxes, on TLS and STARTTLS, instead of relying on permissive defaults.
- Reject unencrypted IMAP at the public API boundary, including connection
  tests, folder discovery and job creation. Local compatibility mode is unchanged.

### Added

- Added imapsync-compatible advanced migration modes in the expanded options
  menu: verbose-only, credential check, folder-size report and folder creation
  without message transfer. The selected modes are passed to imapsync as
  `--dry`, `--justlogin`, `--justfoldersizes` and `--justfolders`.
- Reject conflicting preflight modes and their combination with strict mirror.
  Demo preflight runs no longer report simulated messages as transferred.

- Added credential-free SQLite job history with schema versioning, bounded
  snapshots and recovery after application restarts.
- Added storage health reporting and a persistent Docker data volume.
- Added an opt-in public gateway with signed guest sessions, CSRF protection,
  per-session/direct-IP request limits and job ownership isolation.
- Added a per-session active migration limit and persisted credential-free job
  ownership across restarts.
- Public mode now accepts only publicly routed IMAP hosts/IP addresses on ports
  143/993, blocking private-network and cloud-metadata targets.
- Added AES-256-GCM credential envelopes with per-job derived keys, expiry and
  renewable exclusive SQLite leases.
- Added a separate one-job worker process for migrations, connection tests and
  folder discovery; its structured protocol is redacted and never includes
  mailbox passwords or the master key.
- Added an independently deployable authenticated worker service with a separate
  durable queue, bounded retries, API reconnect support and isolated Compose
  resources.
- Added X25519 recipient envelopes with HKDF-SHA256 and AES-256-GCM, allowing
  the API to submit jobs without holding any key capable of decrypting them.
- Added atomic prepare/activate admission, replay-resistant cancellation,
  a single-service database lock and bounded queue/event retention.
- Added a demo hard-kill drill for native processes and two hardened CI
  containers, including API reconnect, worker retry and strict-mirror protection.

### Changed

- Raised the minimum Go version to 1.25 and selected the current pure-Go SQLite
  dependency line so known fixed Windows dependency vulnerabilities are not
  retained in release binaries.
- Interrupted local jobs are restored as failed; independent hosted jobs can
  reconnect to their worker record without resubmitting passwords.
- Strict mirror never automatically retries after a failed/interrupted attempt.
- Worker HTTP redirects are refused; non-loopback plaintext transport requires
  an explicit private-network opt-in, and tokens cannot be passed as CLI flags.
- Corrected a race between worker status reads and event-sequence reads, and
  preserved observable jobs during transient worker transport failures.
- Technical event messages and folder display values are length-bounded before
  entering browser or persistent history.

## [0.3.0-preview] - 2026-09-01

### Changed

- Renamed the product from Mailbox Migrator to MoveMailbox.
- Added `MOVEMAILBOX_*` configuration variables while keeping the legacy
  `MM_*` names compatible during the preview transition.
- Windows and Docker binaries are now named `movemailbox`.
- CI now enforces formatting, race-enabled tests, vetting and vulnerability
  scanning, cross-compiles Windows/Linux/macOS targets, and verifies a Docker
  build. All GitHub Actions are pinned to immutable commit revisions.
- Go 1.27.0 is the reproducible build toolchain while Go 1.23 remains the
  module's minimum language version.
- Docker builds pin Go and imapsync images by digest, include version metadata,
  run as a non-root user and expose a health check.

### Added

- Added live source-folder discovery and selective folder migration.
- Added destination subfolder support through imapsync `--subfolder2`.
- Added strict destination mirroring with a destructive warning, double UI
  confirmation and server-side confirmation validation.
- Connection ports are now automatic by default, with a manual override inside
  the advanced connection settings.
- Both IMAP connections must be verified before a migration can start.
- Source and destination cannot point to the same mailbox.
- Password fields are cleared from the browser after a job is accepted.
- Added an exact HTTP `Host` allowlist for custom domains and reverse proxies;
  loopback hosts remain automatic.
- Added a bounded job capacity and TTL-based cleanup for terminal in-memory
  history, with environment and CLI configuration.
- The Compose profile now uses a read-only root filesystem, tmpfs for secrets
  and imapsync working data, dropped capabilities, resource limits and a
  graceful shutdown period.
- Added explicit licensing-status documentation; choosing a MoveMailbox source
  and distribution license remains an owner decision before general release.

### Fixed

- Connection checks now use a native TLS-validating IMAP client instead of
  launching imapsync with temporary credential files.
- imapsync passwords now travel only in dedicated child-process environment
  variables and are scrubbed from job errors, logs and API responses.
- Concurrent stdout/stderr draining, bounded cancellation and platform process
  handling prevent stalled or orphaned imapsync jobs.
- Progress parsing now understands current imapsync output and exposes stable
  machine-readable phase codes with indeterminate progress when totals are not
  known.
- Job history, event replay and browser logs are bounded; SSE reconnects use
  sequence IDs and explicitly report gaps rather than silently losing events.
- Graceful application shutdown rejects new work, cancels queued/running jobs
  and clears stored credentials.
- The local HTTP API now validates Host, Origin, Fetch Metadata and JSON
  content types, returns structured errors and serves cache-validatable assets.
- The embedded interface now supports Russian and English, accessible modal
  focus handling, bounded log rendering and reliable completed-job streams.
- Successful IMAP checks no longer fail when a server closes immediately after
  logout, and the connection-mode regression suite is stable under repetition.
- Connection settings are locked and revalidated while a browser-side check is
  in flight, preventing a stale verification result from authorizing changed
  migration credentials.
- API validation now bounds server names, usernames, passwords and folder names;
  the HTTP server also limits request-read time and header size.
- Every folder advertised by the demo engine now transfers representative data.

## [0.1.1-preview] - 2026-08-20

First public preview.

### Added

- Embedded responsive web interface for IMAP source and destination settings.
- Safe demo engine that never contacts external mail servers.
- `imapsync` adapter with passwords passed through protected temporary files.
- Connection checks, live progress, cancellation and in-memory job history.
- Docker and Compose configuration for local self-hosting.
- Windows preview launcher and diagnostic launcher.

### Fixed

- Windows startup now opens the browser only after the server is ready.
- A busy local port reuses an existing Mailbox Migrator instance or selects a
  free port instead of silently failing.
- Windows startup diagnostics are written to `mailbox-migrator.log`.

[0.1.1-preview]: https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.1.1-preview
[0.3.0-preview]: https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.3.0-preview
