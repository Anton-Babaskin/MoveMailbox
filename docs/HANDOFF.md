# Engineering handoff — 2026-12-22

## Website downloads — #111, fix/111-release-downloads (2026-12-24)

- Based on c29279f and main 76995d6. Resolved the CSS conflict, retaining the
  desktop quit/retry controls and download styles. The embedded export stays
  independent of GitHub; its download page links to the localized public page.
- Pages now runs `npm run build:static`: fetch the latest stable release once,
  check all five named downloads against sizes and SHA256SUMS.txt, then build
  versioned HTML links and add CSP. No prerelease fallback or test data in Pages.
- Passed: 16 release tests, 13 SDK/UI tests, typecheck, actionlint, go vet and
  go test. With isolated synthetic responses, all six RU/EN/UK pages had five
  links and matching hashes each, no password inputs; the unchanged site check
  passed (243 URLs). Embedded export and check passed separately. npm audit
  reported a moderate semver advisory. Docker not run locally.
- Live GitHub returned 404 for latest stable; no public archives verified yet.
- Order: merge #111 first, release second. The program embeds these pages, so a
  release from older main would ship the old texts. Until the release exists the
  Pages build of main fails on purpose and the published site stays as it was.
  Then run Website Pages on main and check the actual downloads.

## Local release: safe launch (2026-12-23)

- Owner priority: finish the local version on every OS, before the hosted service.
  Three PRs: safe launch (this one), visible demo marking, native package and real
  transfer acceptance. No tag or release without authorization for that version.
- `--open` reuses a running instance only when its health reports the same engine
  and in-process execution; otherwise it exits without starting a second copy.
- `CheckVersion` runs `imapsync --version` with no server or credentials. 2.314 is
  the oldest release exercised here; Docker still pins 2.319.
- Tests start the built program and prove both refusals. The upstream standalone
  macOS binary does not start on macOS 27 (missing Perl 5.30), so macOS
  instructions use Homebrew.
- A second real copy on another port still shares the history file; not solved here.
- Next two steps: (1) demo marking before data entry and in results; (2) acceptance
  of all five archives, including a real local transfer. Nothing was released.

## Self-hosted website fonts (2026-12-22)

- CI builds failed repeatedly in `next/font/google`: Google sometimes returns font
  links without a file extension, which the Next loader cannot parse. The same
  14 WOFF2 files now live in `web/fonts/` and load through `next/font/local`.
- Files were compared byte for byte with a previous build. A build with outbound
  web access blocked passed, and 12 Chrome screenshots of six pages matched exactly.
- Only the temporary fallback metrics, visible before a font loads, differ slightly.
- To update a font, replace its subset files and ranges in `web/lib/fonts.ts`.

## Shared secret redaction (2026-12-22)

- PR #100 is merged in main fccf05a, after #99 in 90bda9f. It adds a
  dependency-free `internal/redact`, used through `Request.Redact` and
  `Endpoint.Redact` instead of separate copies in api, jobs, worker and migrator.
- Reproduced first with synthetic passwords: the imapsync adapter left the tail of
  a password that contained the other one. No real leak was observed. Existing
  masks are unchanged; `currentFolder` is now redacted in local modes as well.
- Review found that a password overlapping itself still left a tail; matching is
  now a single linear pass over all overlaps, without storing every occurrence.
- Tests cover both password orders, partial and self overlap, an exhaustive
  comparison on short texts, the actual child-process output path, HTTP details,
  SSE, job view, SQLite files (open WAL and after shutdown) and UTF-8 limits.
- Not covered: a password transformed by the server or imapsync (for example
  base64 or IMAP quoting) does not match literally. Clearing helpers are unchanged.
- Next two steps: (1) safe responses for unknown manager errors; (2) job admission
  without waiting for the worker under the global lock. Nothing was deployed.

## Unknown manager errors (2026-12-22)

- Audit step 3, finding S3. `writeManagerError` keeps every known status and code but
  answers with fixed texts; anything unknown is 500 `internal.error`.
- The log gets only the operation and Go error type, never the error text.
- This closes a defensive gap; no actual leak was observed. `/api/health`,
  `/api/ready`, request validation and message language are unchanged.
- Next two steps: (1) job admission without waiting for the worker under the global
  lock; (2) the same for eviction. Nothing was deployed.

## Public target policy (2026-12-22)

- Go 1.27.5 PR #98 is merged in main 18192d4. Branch `fix/ssrf-embedded-ipv4` is
  the next audit step: only `internal/api/target_policy.go` changes behavior.
- New tests failed on the old policy first. They also exposed a gap the audit
  missed: an IPv6 zone suffix skipped the existing reserved list. IPv6 targets
  must now be zone-free and inside 2000::/3, minus special-purpose ranges.
- Tests use literals and a fake resolver, with no external network. They prove the
  policy decision, not actual reachability of those addresses from any host.
- Unchanged limits: DNS can change after validation, so the worker egress firewall
  stays mandatory. Environments depending on DNS64/NAT64 are
  not supported in public mode; the decision uses returned addresses only.
- Next two steps: (1) shared secret redaction with overlapping-password tests;
  (2) safe responses for unknown manager errors. Nothing was deployed.

## Go 1.27.5 toolchain (2026-12-22)

- Owner approved the [audit plan](AUDIT-2026-12.md) (PR #97): ten small
  PRs, starting with this one. Branch `build/go-1.27.5`; no Go source changes.
- CI on PR #97 failed at govulncheck: five reachable standard-library advisories
  in pinned Go 1.27.3. Module toolchain, CI, release and Docker builder now use
  1.27.5; the gate itself is unchanged. The new image index digest was checked
  against its content, and its linux/amd64 config reports Go 1.27.5.
- Docker is not installed on the development machine: image build and container
  drills are verified only by CI. See the PR for exact-SHA results.
- New VPS is not configured yet; the owner plans it in the coming days. Nothing
  was deployed, and the runtime image recorded below is still the older build.
- Next two steps: (1) SSRF ranges with embedded IPv4 addresses; (2) shared secret
  redaction with overlapping-password tests. Client-IP limits behind nginx will
  use a trusted proxy (owner delegated the choice); nginx changes wait for the VPS.

## Job admission outside the manager lock (2026-12-22)

- Audit step 2a, finding C1. `Manager.start` reserves the job ID, total slot and
  owner slot, releases the lock while the worker stages credentials, then rechecks
  shutdown and saves the snapshot before activation. The order is unchanged.
- Reservations are invisible to clients. Shutdown cancels and waits for them, and
  the worker is closed only after cleanup. A failed or lost `Prepare` and a failed
  save release the slot and delete the staged credentials.
- Barrier-based tests failed or timed out on the old code. A test with the real
  worker service drops the staging response: no envelope and no migration remain.
- Still under the lock: SQLite writes, and worker/store deletion during eviction.
  A hanging worker can therefore still delay requests there; that is step 2b.
- If the worker is unreachable during cleanup, the staged job stays inactive and its
  encrypted credentials remain until they expire.
- Next two steps: (1) eviction outside the lock, step 2b; (2) one owner-scoped code
  path instead of method pairs, step 5. Nothing was deployed.

## Hetzner exit and ordinary-VPS recovery (2026-11-06)

- Owner authorized copying MoveMailbox before deleting the old Hetzner host;
  destination is an ordinary VPS, not Proxmox. Source was off, then the owner
  powered it on. No virtualization-host/VPN/other-VM changes or deletion.
- [Recovery receipt](RECOVERY-20261106.md): four encrypted VM archives saved
  outside Hetzner/Git, plus full all-ref Git bundle and checked release packages.
  Private age identity stays on the owner's workstation, separate from archives.
- Gracefully paused admissions/writers, validated paired SQLite snapshots, then
  returned the old API/worker/proxy/timers to service. Current retained job counts
  were 0/0, envelopes 0. Historical local snapshots preserved privately.
- All archive authentication/checksums passed. Preserved worker key pair/token,
  session secret and TLS key/cert matched. Actual copied databases and exact
  images booted in fresh internal-only local Docker; a new demo job completed
  with 184 synthetic messages and zero terminal envelopes. No real mail traffic.
  Test containers stopped; original/older test resources preserved.
- Owner has approved app hostname on port 18443 for the old setup, but the new
  VPS can use an approved ordinary HTTPS origin. Reissue certificates/update
  DNS for the new IP; do not reuse the October DNS challenge or blindly overlay
  old network/firewall files. Saved SMTP timer/code exists, private notify.json
  did not: no configured email delivery to migrate.
- Next two steps: owner protects a second off-server archive/identity copy and
  supplies the new VPS SSH endpoint; then deploy a fresh closed pilot, adapt
  egress/HTTPS/DNS, verify one real transfer and explicitly approve public access.
  Local encrypted archives and identity do not travel through GitHub; another
  computer needs the owner-provided private recovery materials, not chat history.

## Launch endpoint and operator delivery (2026-10-23)

- Audit PR #73 is merged in main 3b365ca; exact-head/main CI, Pages deployment
  and native release v0.5.0-rc.2 all passed. Post-deploy live SEO checked 243
  sitemap pages/281 internal URLs. Eight superseded bot PRs closed; #68 is a
  nonblocking development-types update. See the merged PR's final evidence.
- Owner initially requested 443, then confirmed it still belongs to Amnezia.
  Keep existing 18443; do not alter VPN/virtualization-host routing or buy an IP
  on the owner's behalf. Proposed app subdomain/DNS approval is pending;
  [endpoint runbook](LAUNCH-ENDPOINT.md) separates required owner inputs from
  VM work. Existing stage continues unchanged and invitation-protected.
- Owner selected SMTP, not Telegram. Branch `ops/smtp-launch-alerts` adds a
  separate bounded delivery timer: fixed allowlisted check names only, verified
  TLS before authentication, dedup/escalation/recovery and retry without losing
  the delivered baseline. Hidden interactive private configuration avoids
  passwords in chat/arguments/logs. [SMTP runbook](SMTP-ALERTS.md).
- Focused SMTP tests: 13 passed; complete Python harness suite: 87 tests, one
  local missing-age skip. Documentation checks and systemd unit validation passed
  (DrvFS permission warnings locally; installation explicitly uses root 0644).
  CI also validates operator unit syntax. No new mail-provider load performed.
- SMTP credentials/inbox receipt, DNS/certificate issuance and actual app-origin
  acceptance remain pending; prepared code is not configured delivery or launch.
  Next two steps: install reviewed notification units and obtain private SMTP
  settings; then apply the approved origin/certificate route and run one final
  browser/real-mail acceptance before opening access. No website redesign.

## Return-from-leave audit (2026-10-23)

- Clean main c9f84f5 synchronized with GitHub; branch
  `audit/october-launch-readiness`. Owner requested code/site/repository audit,
  fixes and self-run acceptance, so website changes are limited to confirmed
  integration/build/download defects; no redesign or Claude PR merge.
- [Launch readiness](LAUNCH-READINESS.md) separates a finite free-MVP launch path
  from later billing/PostgreSQL/team features. Public Pages is still preview;
  working API/UI requires the same chosen HTTPS origin and public-exposure choice.
- Fixed two browser-reproduced P1 issues: cancellation POST lacked JSON header
  (real API rejected with 415); strict-mirror consent survived provider changes.
  Added narrow regressions; no removal of existing safety gates.
- Go 1.27.3, SQLite 1.60.1/x/sys 0.49.0, Next 16.4.2, React pair 19.3.1,
  sharp 0.35.5/source-map-js 1.2.2 and reviewed SHA-pinned Actions updates.
  Local Go race/vet/vulnerability scan passed (zero reachable advisories);
  production npm audit zero. Python 74 tests, one missing-age local skip;
  SDK/mirror tests nine passed. Docs/source type checks passed.
- Live SEO full check passed 243 sitemap pages/272 internal URLs after a
  transient 503 on the initial attempt. Static export and Windows CSP build
  fixed/checked; download entry points no longer frozen on old v0.4.0.
- Native Windows browser demo verified fields, check/folders, INBOX 184 result,
  active-job reload, and mirror-reset fix. Rebuilt the executable with the cancel
  fix; actual browser cancellation now reaches cancelled state with controls
  restored, instead of HTTP 415. History persisted across the native restart.
  These results are not a native real-provider acceptance.
- Browser screenshot also revealed cancelled counters reset to zero despite
  copied-folder events. Explicit cancellation now keeps last observed partial
  transferred/skipped/bytes in its terminal view/event, with a focused Go test.
  Final Windows browser recheck cancelled immediately after first INBOX progress:
  cancelled view retained 184 messages/38 MB demo counters. These observations
  are not a guaranteed final provider-side inventory or real-Windows IMAP proof.
- Both backend CI (39941673906) and website build (39941673902) passed for
  382c9cabe84ce21bfbc872200865cd6ef7ad38de. Built that exact source archive on
  the VM, including real imapsync trusted/untrusted/wrong-peer TLS/STARTTLS checks.
  Drained transactional promotion succeeded; runtime reports v0.5.0-rc.2,
  `imapsync-remote-worker`, storage healthy/readiness 200. Immutable image:
  `sha256:a59a2e3887abf76cad399cf4e45ed80752575f95891f8161e1f376595c6a3c1a`.
  Prior c3b4994e image and validated local metadata snapshot remain for rollback.
  API/worker stay non-root/read-only; HTTPS proxy, keys, routing and VPN untouched.
  About 24 GiB remain free after builds; monitor refreshed and healthy, ~51 TLS days.
- Fresh external HTTPS/worker real-mail acceptance passed with retained fixture
  `MoveMailbox-HTTPS-8baca049a103`: synthetic attachment copied once, repeat
  copied zero; body hash, flags and internal date matched; source unchanged.
  The initial fixture `MoveMailbox-HTTPS-7f5944a1af48` overlapped a load run:
  harness aborted without printing its protected error details, but read-only
  stores proved its single job completed/copy=1 and envelopes=0. Serialized fresh
  acceptance passed. Do not run acceptance and rate-limit load concurrently.
- Post-promotion HTTPS readiness load: 80 requests/four clients, 27 HTTP 200 and
  53 expected 429, p95 350.85 ms, max 419.96 ms, 18.82 s including recovery.
  Three recovery requests were 200. Guest/CSRF/Origin/Host and temporary invite
  revocation passed; no provider load. Final read-only stores: three completed
  API/worker records, no active work, zero envelopes; monitor healthy.
  No broader/public launch is implied.
- PR #73 contains the audit and this evidence-only follow-up. Final-head CI must
  be green before merge. Native publication is separate from deployed runtime;
  use the actual Releases page/workflow result, never infer it from the image tag.
- Release metadata prepared for v0.5.0-rc.2, with explicit verification limits;
  README and website both link to the release index rather than freezing users
  on an obsolete security preview. Publication remains gated by the tag workflow.
- Final head 8542a6d passed all backend CI gates, but Pages exposed a Turbopack
  Google-font module-resolution failure. Production builds now explicitly select
  supported Webpack in all three entry points; fonts/design remain unchanged.
  Require fresh exact-head backend/site CI before merge, not the earlier green run.
- Next two bounded stages: (1) finish audit merge/security preview publication
  and verify public static deployment; (2) owner choices for production origin,
  alert delivery/renewal credentials and distribution license, then limited free
  launch. No new billing/PostgreSQL project; backups remain deferred by owner.

## VM capacity and operator monitoring (2026-09-30, technical scope)

- Owner approved stage 1 and VM-only root expansion. Revalidated 50 GiB disk,
  ext4 root `/dev/ubuntu-vg/ubuntu-lv` and 24 GiB free in its VG. Online
  `lvextend --resizefs` expanded root from about 24 to 48 GiB. Free root space
  increased from 5.4 to about 29 GiB (38% used). No partition, virtualization
  host, firewall, VPN, credentials or runtime image change. API/worker healthy;
  readiness 200 and container start times unchanged.
- Branch `ops/staging-monitor`: private five-minute systemd diagnostics for
  root space/inodes, selected container state, authenticated API/worker
  readiness, aggregate queue delay/stalled progress/recent failures/envelopes,
  installed certificate expiry and actual loopback served-certificate trust/name
  and copy match. No credential/event/snapshot payloads or job IDs in reports;
  SQLite query-only reads include committed WAL. No automatic restart/replay.
- Added [monitoring runbook](STAGING-MONITORING.md). Alerts and recoveries are
  deduplicated into local journal plus atomic root-private state; no outbound
  channel or independent external heartbeat yet. Root/Docker access remains
  privileged, despite the read-only commands and systemd filesystem hardening.
- Local Linux/WSL Python: 74 tests ran with one missing-age integration skip;
  12 new monitor tests cover fault thresholds, committed WAL, redaction,
  expiry/mismatch, queue/error counts, dedup/recovery and corrupt/unsafe state.
  Go race tests and vet passed; Go formatting clean; docs check passed.
- Initial PR #59 CI at a497899 stopped during old ENOSPC lab setup, before
  active application testing; the latest main CI also failed at that setup.
  Original Docker stderr was withheld, so the exact old failure is not proven.
  Found/reproduced a real launcher flaw: hashed subnets could collide with
  retained stopped labs. Launcher now inspects IPAM and selects a free /28;
  no existing networks removed, concurrent allocation still fails closed.
  A real WSL Docker occupied-candidate test passed; only its two newly created
  empty networks were removed. Four additional offline tests cover collisions,
  full/invalid inventory and error redaction. ENOSPC errors now include a fixed
  operation label, not Docker arguments/environment/output.
- Read-only VM candidate probe under a transient systemd filesystem sandbox
  passed in about 0.6 s: no alerts, API/worker ready, two completed jobs per
  store, zero envelopes/active work, served certificate matches and about
  74 days remaining.
- All seven CI checks passed at 2abe88718ea01196d3907726e8d0ecaef1fe50bd
  (run 36711089681), including ENOSPC/crash tests with the corrected launcher.
  Installed the three monitor files from that reviewed Git archive on the VM;
  verified checksum, inventory and root-controlled previously absent targets.
  Permanent timer enabled at 11:58 UTC; first actual hardened unit run succeeded,
  no alerts; root-private state 0700 and JSON/lock 0600. Next automatic run was
  scheduled five minutes later. API/worker/proxy image IDs and start times were
  compared before/after and unchanged. Final evidence-only commit is in PR #59;
  merge requires green checks for that exact final head too.
- Runtime stays v0.5.0-rc.1, image
  `sha256:c3b4994e0692a0c1d34a65066f00296e524cccbbbdf606bbc4429b3f99a4f7ca`.
  No new mail/provider load test needed for this operator-only stage.
- Next two concrete steps: (1) real native Windows IMAP acceptance using a
  compatible imapsync plus owner-approved license choice before stable;
  (2) choose/test outbound alert delivery and an independent HTTPS check, then
  owner-controlled certificate renewal automation. Off-site backups stay
  deferred by owner; paid identity/billing and public launch remain separate.

## v0.5.0-rc.1 published and promoted (2026-09-30, technical scope)

- PR #56 merged after all seven CI checks passed for full source commit
  `303e1053762bb3ba3aee366fac5360fc8e9aebcb`. That reviewed commit is in main and
  is the immutable candidate tag target. Release run `36700102165` passed build,
  Linux/Windows native acceptance and publication. Five native archives plus
  checksums are available at [v0.5.0-rc.1](https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.5.0-rc.1).
  The same native acceptance also passed on the owner's Windows machine using
  temporary loopback/demo state, without touching installed runtimes.
- Built Docker from that exact Git archive on the VM, including passing real
  imapsync TLS/STARTTLS trusted/untrusted/wrong-peer tests. Promoted idle API and
  worker with the transactional updater after explicit read-only drained checks.
  Runtime immutable image:
  `sha256:c3b4994e0692a0c1d34a65066f00296e524cccbbbdf606bbc4429b3f99a4f7ca`.
  Rollback image `sha256:c4abfb457b32a262d8840c2c9254528df9193e998498377b6cbba85dd6b44862`
  remains installed, with a validated local pre-update metadata pair.
- Both runtime containers are healthy, non-root/read-only. Health reports
  `0.5.0-rc.1`, `imapsync-remote-worker`; readiness is 200. HTTPS proxy was not
  restarted. External trusted TLS/invitation/guest cookie/CSRF/Origin/Host and
  invitation revocation passed. No host routing, VPN or credentials rotated.
- Fresh authorized real-mail HTTPS acceptance passed: one synthetic message with
  64 KiB attachment copied; repeat copied zero; body hash, flags and internal date
  preserved; source unchanged. Retained fixture `MoveMailbox-HTTPS-87cca49047b8`.
  Read-only post-run checks: two API and two worker jobs completed, zero remaining
  credential envelopes.
  This is Mail-in-a-Box evidence, not universal exactly-once/provider coverage.
- Follow-up branch `ops/rc-promotion-handoff`: fixed two operator preflight
  defects found during promotion. Updater used to validate drained state only
  after service stop; it now refuses existing active API/worker work/envelopes
  before downtime. Authority helper read status at the wrong snapshot level,
  incorrectly rejecting retained terminal history; both now share a read-only
  guard. It still requires an exclusive window, not a concurrent admission lock.
  Linux Python suite: 58 tests, one missing-age integration skip. CI installs age.
- Resource observation: VM disk 50 GiB, root LV only 24 GiB, free VG 24 GiB;
  root has about 5.4 GiB free after the build. No disk resize or cache deletion
  performed. Owner approval is needed before changing the root LV allocation.
- Next two stages: (1) operator observability/alerts for storage, queue failures,
  readiness and certificate expiry, plus approve the VM-only root LV expansion;
  (2) real native Windows migration acceptance with a compatible imapsync and
  owner license choice before stable distribution. Paid identity/billing and
  automated certificate renewal are still pending; candidate != public launch.

## Native release candidate pipeline (2026-09-30, technical scope)

- Synchronized main; PR #45 was already merged. Reviewed backend dependency PR
  #51 at 99d99f5 (seven successful CI checks) and merged it; SQLite is 1.59.0.
  Website PRs were not changed or merged by this agent. Claude's subsequent
  already-merged changes were received by a safe fast-forward.
- Active branch: `release/embedded-native-rc`. Found a release-path regression:
  current Go API serves `internal/web/out`, but native packaging did not export
  it. A current-source native build would serve homepage 404. Published
  v0.4.0-preview uses the legacy UI and is not affected. Docker already exports
  the new interface.
- Native release now exports the existing API-enabled interface before build,
  records executable dependencies and waits for Windows/Linux native archive
  acceptance. All five archives/checksums are inspected; loopback demo verifies
  pages/assets/CSP, selected-folder result, SQLite restart and password absence.
  ARM/macOS are cross-built, not natively exercised. No website design changed.
- Manual candidate validation does not publish; stable packaging refuses a
  missing owner-approved LICENSE. The planned candidate is v0.5.0-rc.1; it is
  not described here as published before the workflow succeeds.
- Local checks: pinned Go 1.27.0 `go test -race ./...` and `go vet ./...` passed;
  export/check passed (247 rendered pages, 243 sitemap URLs before Claude's latest
  link-only update); six SDK tests passed; Linux/WSL Python harness suite passed
  with one missing-age integration skip; seven release validation tests passed.
  Full operator harnesses use Linux/WSL, not native Windows (POSIX operations).
  CI installs age and remains required for the exact pushed SHA.
- VM API and worker were healthy, readiness 200, still staging-5b55549. No VM
  image, secrets, external routing or VPN configuration changed during these
  pre-release checks. No new real mailbox test was performed yet.
- Next two steps: (1) after green technical CI, merge and publish the candidate
  only after native acceptance succeeds; (2) promote the reviewed Docker commit
  to idle staging with the transactional updater, then check HTTPS and one
  authorized isolated mail fixture. Licensing, automatic certificate renewal,
  paid identity/billing and public-launch gates remain separate pending work.

## Website: internal links and IndexNow (2026-09-30, website scope)

Branch `claude/website-seo-scqzs2`; only `web/`, `.github/workflows/pages.yml`
and this section changed. Nothing under `internal/` was touched.

- Status before the change: live site passes `npm run check:live` (243 sitemap
  pages, 272 internal URLs, canonicals, redirects, real 404). No technical block
  on indexing was found; the actual indexed count is visible only in the
  owner's Search Console "Pages" report.
- Internal links. The homepage linked to 18 pages and to none of the route or
  IMAP host pages. It now carries the "popular routes" block (7 route pages)
  and a row of IMAP host links under the quickstart tiles (per-language set).
  IMAP host pages link to hosts of the same group. The "other routes" block on
  route pages used to show the same first eight routes everywhere; it now puts
  routes with the same source or destination first and fills the rest in a
  rotation, plus a link to the provider hub pages of both sides. Minimum
  inbound internal links, measured on the build: route pages 3 → 8, IMAP host
  pages 3 → 8.
- IndexNow. Key file `web/public/<32 hex>.txt` (public by protocol design, not
  a secret). `scripts/indexnow.mjs` runs in the Pages build on `main` before
  deployment, diffs the new sitemap against the live one (new, changed lastmod,
  removed); the first run, when the live key file is still 404, submits the
  whole sitemap. A separate `indexnow` job posts to api.indexnow.org after the
  deployment; it is `continue-on-error` and has no permissions. Google does not
  use IndexNow; this is for Bing, Yandex and other participants.
  `check-export` now fails if the key file is missing, duplicated, mismatched
  or blocked by robots.
- After merge (PR #54, a2c5c35): deploy succeeded; the first IndexNow POST
  6 s after deploy got 403 SiteVerificationNotCompleted (key file not yet
  served). Re-run from CI was not permitted to the agent, so the same 243-URL
  payload was submitted once manually: HTTP 200. The job now retries 403/429/
  5xx/network errors up to four times with growing pauses.
- Verified locally: `tsc`, `build:static`, CSP on 246 pages, `npm run check`,
  browser audit on 13 pages (headings, alt, empty links, duplicate ids), CLS
  0.0000 at 1440 and 390 px, no horizontal overflow at 390 px, dry run of the
  IndexNow diff (first-run path: 243 URLs; diff path: 0 changes against live).
  The real IndexNow POST happens only in CI after merge.
- Next two steps: (1) owner: add the site to Bing Webmaster Tools (it can
  import from Search Console) to see IndexNow acceptance, and keep requesting
  indexing for key URLs in Search Console; (2) website: prototype the paid
  cabinet from `docs/PAID-ACCOUNT-DESIGN.md` as a static, clearly non-functional
  mock until the backend identity/payment API exists.

## Owner access, real HTTPS mail and paid-account brief (2026-09-15)

- Merged PR #44 after all seven checks succeeded for 0aad8b1. Current work:
  `ops/owner-pilot-account-brief`; no website files changed.
- Issued named owner pilot access, verified it over public trusted TLS. The
  generated password is in an ACL-protected local file outside Git; only the
  salted hash was sent to the gateway password file. Secret is not synchronized
  between computers. `scripts/pilot-access.py` refuses silent account replacement.
- Real authorized disposable-mail acceptance through external :18443 passed:
  one synthetic message plus 64 KiB attachment, selected folder and destination
  subfolder, exact body hash/flags/internal date, unchanged source, repeat copied
  zero messages. Fixture retained: `MoveMailbox-HTTPS-5cf13b72e03b`. API reported
  `imapsync-remote-worker`. No destructive mode or broad mailbox sync was used.
- Added [paid-account design brief](PAID-ACCOUNT-DESIGN.md) for Claude: three
  sections, progressive complexity, purchase -> verified email link -> account,
  honest state handling and backend ownership/payment requirements. This is a
  design specification, not implemented billing or account functionality.
- Next: implement verified-email identity and idempotent payment entitlements;
  Claude can prototype the specified cabinet in parallel. Automatic certificate
  renewal still needs a DNS automation/delegation mechanism: manual TXT does not
  suffice, and no DNS-provider API credential is configured. Current expiry:
  2026-12-13. Do not claim renewal is automated.

## External HTTPS :18443 verified (2026-09-15)

- PR #41 is merged; continued from updated main on `ops/pilot-18443`.
- Owner's Proxmox dump confirms public :443 belongs to Amnezia Xray and :8443
  to OpenVPN Cloak. Docker DNAT precedes custom PREROUTING rules. Earlier claims
  that the provider intercepted traffic or that DNAT was missing were incorrect.
  Owner removed the custom :8443 rule and added exactly one :18443 -> VM :443.
- Updated only public pilot nginx upstream authority to :18443. API AllowedHosts
  changed through the idle guarded script; same immutable image, worker start
  time unchanged. UFW on the VM now allows TCP :443 on ens18 to the VM address.
- Proxy is running with `unless-stopped`, read-only root filesystem, resource
  limits and nginx workers as UID 101. The master requires NET_BIND_SERVICE,
  CHOWN, SETUID and SETGID; it is not a fully rootless container. API and worker
  are healthy. Certificate expires 2026-12-13; renewal still requires manual DNS.
- External direct TLS smoke passed with normal trust verification: anonymous
  rejection, temporary invitation, readiness, secure session cookie, missing
  CSRF rejection, matching-Origin input validation, wrong-port Origin rejection,
  wrong Host and next-request revocation. No mail job submitted. Temporary
  invitation removed. Permanent tester credentials have not been issued.
- Next: issue named pilot credentials through a private channel and perform one
  invited-user migration acceptance; automate renewal before certificate expiry.
  The owner-added NAT rule's reboot persistence is not verified.

## HTTPS certificate and VM gateway staged (2026-09-14)

- DNS-01 certificate `staging.movemailbox.com` is present on the VM and valid
  through 2026-12-13. Certbot is installed; manual DNS validation is not an
  automatic renewal strategy.
- VM API was recreated with the existing immutable image digest and the approved
  external authority `staging.movemailbox.com:8443`; worker and data volumes were
  not restarted or changed. Both containers are healthy.
- A rootless-worker nginx gateway is running on VM `:443`, using the certificate,
  Basic Auth pilot gate, request limits and no-cache proxy settings. It keeps API
  `Authorization` private and proxies only to loopback.
- Historical external :8443 checks returned a Fastly certificate. Subsequent
  host diagnostics identified Docker's OpenVPN Cloak on that port; the earlier
  attribution to missing DNAT/provider interception was not supported.
- No permanent tester credential was issued or printed. The gateway remains a
  closed pilot and is not considered externally reachable until certificate and
  Host checks pass from outside.
- Next: confirm the exact Proxmox DNAT rule, then run external TLS/Basic Auth and
  browser-origin checks. After pilot acceptance, automate certificate renewal.

## External-port Origin compatibility (2026-09-14)

- Found a pilot configuration defect: nginx stripped external `:8443` from
  Host, while browser Origin retains it; requestGuard correctly rejected the
  mismatch. Both pilot configs now preserve the fixed external authority.
- Added guard regression cases for matching port, stripped port and wrong-port
  Origin; HTTPS smoke now includes actual browser Origin/Sec-Fetch-Site headers.
- VM still requires adding `staging.movemailbox.com:8443` to AllowedHosts and
  recreating the idle API container before the corrected gateway can be used.
  No runtime protection has been relaxed; configs are not deployed yet.
- Owner reported external 8443 NAT configured. DNS A resolves correctly. First
  DNS-01 validation failed because TXT was not published yet. TXT subsequently
  appeared; a new manual challenge is pending replacement TXT. Certificate not
  issued, HTTPS not publicly active. Certbot installed on VM, containers unchanged.
- Next: complete DNS challenge, then deploy gated HTTPS with external-port
  authority preserved and test browser-like POST/CSRF from outside.

## Bounded HTTPS load and invitation gate (2026-09-14)

- Continued technical PR #41 on `ops/recovery-https-pilot`. Main advanced with
  website handoff notes; preserved both sections when resolving the docs-only
  merge conflict. No Claude PR was merged or website file edited.
- HTTPS readiness load: 80 requests / 4 clients, 22 HTTP 200 and 58 expected
  HTTP 429; p95 222.91 ms, max 224.48 ms. After 12 seconds, three probes returned
  200. Total 13.88 seconds. This measures gate throttling/recovery, not mailbox
  transfer capacity. nginx constrained to 0.5 CPU / 128 MiB; after-run memory
  was 4.305 MiB (not a peak measurement).
- Separate invited-pilot nginx config passed anonymous/wrong-password rejection,
  authorized readiness/session and revocation-on-next-request checks using a
  disposable secret. No jobs submitted, no real tester credentials issued.
- External invitation delivery remains blocked on the owner's access-route
  choice: private network/tunnel versus public endpoint and trusted certificate.
  Do not expose the loopback gateway by changing its bind address blindly.
- Next: agree the tester access route and provision it; then conduct one actual
  invited-user acceptance run. Backend observability requested below is a
  separate useful implementation step, not part of website work.

## Worker recovery and operator-local HTTPS (2026-09-14)

- Branch `ops/recovery-https-pilot`; backend operational scripts only. Website
  PRs remain Claude's responsibility. Staging image remains `staging-5b55549`.
- Live idle staging worker stop/start: readiness `200 -> 503 -> 200`, API did
  not restart, image unchanged; measured drill duration 0.33 seconds. Script
  requires explicit restart flag and an exclusive maintenance window.
- Isolated demo drill passed API kill/reconnect, worker kill/retry, cancellation,
  strict-mirror non-replay, owner isolation and plaintext checks (954 synthetic
  messages). This is not evidence of real-provider IMAP throughput.
- Operator-local nginx HTTPS through SSH passed certificate/hostname validation,
  readiness, Secure/HttpOnly/SameSite cookie, missing-CSRF rejection, valid-CSRF
  input validation, wrong-Host rejection and 64 KiB request limit. No migration
  was submitted. No public ports, DNS or website changes were made.
- See [private HTTPS runbook](PRIVATE-HTTPS-PILOT.md). This prepares a closed
  operator pilot, not a publicly trusted certificate or public launch.
- Next: (1) bounded guest API load through this gateway, checking throttling and
  recovery; (2) invite-based HTTPS access once its exposure/certificate model is
  approved. No additional backup work is scheduled.

## Website security pass and a request for observability (2026-09-14)

Website side, merged in PRs #37 and #39. Nothing under `internal/` was touched.

### Shipped

- **CSP on the Pages build.** The published site was served with no security
  headers at all: GitHub Pages serves bare static files and does not let us set
  any. The same site behind our Go server does have a policy —
  `securityHeaders` in `internal/api` sets it and `internal/web/static.go` adds
  per-page inline-script hashes — but none of that reached Pages.
  `web/scripts/add-csp.mjs` now does the same thing for the export: it hashes
  every inline script and style from the built file and writes the policy into
  `<meta http-equiv>` right after `charset`, before the first script. The policy
  text mirrors `securityHeaders` so the two ways of serving the site cannot
  drift. The step runs only for the static build, so it never stacks on top of
  the server header.
  Verified on the published site, not just locally: every inline script on
  `https://movemailbox.com/` is covered by a hash and no hash is stale, and the
  published page really enforces — an injected inline script and a script from
  `cdn.jsdelivr.net` are both blocked.
- **Dependency freshness.** Dependabot watched `gomod`, `docker` and
  `github-actions` but not npm, so the site's packages had quietly fallen a
  major behind while the Go side stayed current. Added an `npm` entry for
  `/web`, then updated: next 15.5.24 → 16.3.5, react/react-dom 19.1.1 → 19.3.0,
  typescript 5.8.3 → 7.0.2, `@types/*` to current. No known advisory existed on
  the old versions — `npm audit` was clean before and after — this removed the
  drift, it did not close a specific hole.
  Next 16 defaults to Turbopack, which roots itself at the nearest
  `package.json` and refused the `../../sdk` import of the shared guest client.
  The root is now set explicitly to the repository directory; this was verified
  in the container layout (`/src/web` beside `/src/sdk`), because that exact
  import broke the image build once before.
- **Workflow actions.** `actions/setup-node` was pinned to v4.4.0, which targets
  the node20 runtime GitHub is deprecating; that is what the warning on every
  run was about. Bumped setup-node to v7.0.0, upload-pages-artifact to v5.0.0,
  deploy-pages to v5.0.1 and the build's Node to 24.21.0, and gave every pin a
  version comment. `ci.yml` needed nothing: checkout and setup-go are already v7
  on node24.

### Still open on the website side, and not fixable in this repository

HSTS and `frame-ancestors` cannot be set on GitHub Pages: browsers ignore both
directives inside `<meta>`, and Pages sends no headers. Putting the domain
behind a proxy or our own server is the only fix. That is an owner decision, not
a code change.

### Request to the backend: something to put on a dashboard

The owner wants a Grafana dashboard showing site traffic and who used the
transfer. The second half is entirely backend data and there is currently
nothing to read: `grep` over `internal/` and `cmd/` finds no Prometheus
registry, no `/metrics` endpoint, no expvar and no structured logging. Job state
exists only inside `jobs.Manager` and disappears with the process.

Useful without committing to any particular dashboard, and small next to what
`jobs.Manager` already tracks:

- a counter of jobs by terminal status (completed / failed / cancelled), and by
  failure reason where the migrator already classifies one;
- a histogram of job duration, and of messages and bytes transferred;
- a gauge of jobs currently running and of queue depth against
  `Config.MaxConcurrent`;
- a counter of rejected admissions by cause (rate limit, quota, session cap) —
  these are the numbers that say whether the limits are set sensibly;
- anything that lets an operator tell "nobody is migrating" from "everybody is
  failing", which a raw request count cannot.

Please expose them on a separate listener or a path that the public site cannot
reach, and keep mailbox addresses, hostnames and job IDs out of label values —
labels end up in the metric store and in every dashboard screenshot.

The site half of the same dashboard (visits, pages, referrers) is blocked on the
hosting decision above: on Pages there is no origin to receive a beacon, and
sending it to a third party would mean loosening `connect-src 'self'` and
putting foreign JavaScript on the page where people type mailbox passwords.
Once the site is behind a real origin, a self-hosted collector on the same
domain solves it without touching the policy.

## Worker cancellation fix deployed to closed staging (2026-09-14)

- Built `staging-5b55549` from main commit
  `5b55549e8bc4f40075fb42dce254ac76726c6902` using the pinned Docker base
  images. The local build completed the Next.js export and Go package tests.
- The transactional staging updater deployed image digest
  `sha256:c4abfb457b32a262d8840c2c9254528df9193e998498377b6cbba85dd6b44862`.
  It created a paired SQLite snapshot and retained the previous digest
  `sha256:bb696a8a2cc9f3b89d1690842f6d75d45e7bc2620729e5a59d64039a62df2805`
  as the automatic rollback target. No mailbox data or credentials were used.
- Both API and worker containers report the exact new digest and `healthy`;
  `/api/ready` returned `{"ready":true,"status":"ready"}` and the internal
  worker health endpoint reported the imapsync engine available.
- Live cancellation smoke check: an authenticated TCP request with a declared
  but incomplete body returned `400 Bad Request` after the 30-second operation
  timeout. The worker remained healthy and accepted health checks afterward.
  This validates the deployed read-cancellation path, not IMAP throughput.

Next: run one bounded API reconnect/cancellation check after a supervised worker
restart; then prepare the closed HTTPS pilot gate. Off-site backup and public
exposure remain deferred.

## Worker request cancellation audit (2026-09-14)

- Repository audit found that the worker's transient operation and job-admission
  endpoints bounded JSON size but could block while reading an incomplete HTTP
  body. The operation timeout and service shutdown context did not interrupt
  that socket read, so a client that sent a partial request could retain the
  only worker slot and delay graceful shutdown.
- `decodeServiceRequest` now ties request-body reads to the active context. It
  applies a read deadline through `http.ResponseController` and closes the body
  when cancellation fires, with a safe fallback for transports that do not
  expose a deadline. Both operation and admission paths use the helper.
- Added a real TCP regression test covering operation timeout, service shutdown
  during an operation, and shutdown during job admission. No mailbox or VM
  credentials were used.
- Verified locally in the pinned Go 1.27 container: `go test -race ./...`,
  `go vet ./...`, and the Python harness (49 tests, 1 intentional age-tool
  skip). Deployment is pending PR review; no staging image or VM state changed.

Next: merge the green pending PRs, then build/deploy this worker fix as a new
staging image and repeat only the bounded HTTP cancellation smoke check.
## Backend audit: bounded rate limiter (2026-09-14)

Owner deferred off-site backup. Continue backend correctness and security work;
do not keep requesting a bucket as a prerequisite for unrelated development.

Confirmed availability defect in `internal/api/identity.go`: active IP/session
counters were unbounded; after 4096 entries every accepted request scanned the
entire table under its shared mutex. Distinct clients within a minute could
increase both memory and CPU work. The overflow regression failed before the
fix. No exploitation on the VM has been established.

The table now holds at most 8192 combined counters, rejects new identities at
capacity with the existing retry response, retains existing quotas, and clears
expired counters once per minute. Delayed timestamps cannot roll the window
backward. Tests cover capacity/recovery, quota preservation, delayed requests,
and 256 concurrent calls admitting exactly 32 requests. Full Go race tests and
vet are the validation gate. This is a focused audit, not a claim that all
backend code is free of defects. The fix is not yet deployed to the VM.

Next: review/merge the fix after CI and deploy it to the private VM; then audit
worker transient-operation concurrency and cancellation under contention.


## Current state: pilot limits deployed (2026-09-14)

- PR #31 was reviewed and merged after all seven CI checks succeeded.
- Applied the merged pilot limits to the private VM as a configuration-only
  update, retaining the tested `staging-3ab2b71` image and existing secrets.
  Checked the idle queue, stopped both writers, validated a paired SQLite
  snapshot, retained the old Compose override, replaced the profile and
  restarted with rollback on failure. Runtime environment values confirmed:
  concurrency 1, active jobs per guest 1, retained/queued API jobs 32,
  requests per minute 60 per session and 240 per direct peer IP.
- Both containers became healthy. The deployed verifier passed guest cookie,
  CSRF, Host/SSRF, container restrictions, outbound deny rules and verified TLS
  to both authorized IMAP hosts. It performed no mailbox login or migration.
- Snapshot `limits-20260914T083214Z` is retained on the VM along with the old
  configuration. No public access or website change was made by this operation.
- Off-site upload is still pending: no provider/bucket/access has been supplied.
  The earlier local encrypted drill does not close this gate.

Next: obtain the owner's off-site bucket and restricted access, then perform
one encrypted upload/download/restore using an operator-held decryption key.
After that, verify the deployed admission limits under bounded concurrent API
requests and record latency, rejection counts and recovery. Older sections
below are historical evidence, not a request to repeat completed stages.

## VM SSH hardening applied (2026-09-14)

Owner requested practical server hardening with mentoring. Installed the
reviewed SSH profile after an independent key login and sudo check, with a
three-minute rollback timer. Syntax/effective policy, reload and a fresh key
login succeeded; the timer was cancelled. Password login and direct root SSH
are disabled; agent/X11/reverse forwarding disabled; local forwarding restricted
to the loopback API. Real allowed/denied forwarding checks and container health
passed. Existing SSH keys, socket port and application image were preserved.

See [VM security report](VM-SECURITY.md) for evidence, rollback and residual
risks. Full passwordless sudo on the deployment identity remains a root-equivalent
access path. Automatic Ubuntu security updates were already enabled. Off-site
backup remains deferred by the owner.

Next: separate privileged deployment from routine operator access; then add
reviewed VM input filtering and a chosen destination for security alerts.

## Real-mail pilot interruption (2026-09-14)

- The updated image `staging-3ab2b71` was tested against the two owner-supplied
  disposable Mail-in-a-Box accounts through `smoke-private-staging-mail.py`.
  Both IMAP logins succeeded and one synthetic job reached `completed` with one
  attempt. The operator interrupted the run before the remaining acceptance
  cases because the interactive PTY echoed the stdin JSON; the credentials must
  be rotated and must not be reused.
- Post-interruption inspection found zero nonterminal worker jobs and zero
  credential envelopes. The staging containers stayed healthy. Temporary pilot
  scripts were removed from `/home/nomak`; synthetic test folders/messages remain
  for the owner to remove after rotating the disposable accounts. No credentials,
  message content or job IDs are recorded here.
- This was not an acceptance pass. Selected-folder counters, repeat-without-
  duplicates, cancellation and worker-restart recovery were rerun successfully
  below through a no-echo secret channel; no public exposure was changed.

The incident was closed by rotating both disposable mailbox passwords and
rerunning through an SSH PTY with echo disabled and a shell trap restoring echo.
The replacement passwords were supplied once via stdin and were not printed,
stored or committed. Do not paste credentials into chat, commands, screenshots
or Git.

## Real-mail acceptance rerun (2026-09-14)

- On `staging-3ab2b71`, both rotated test accounts authenticated successfully.
  The pilot passed justLogin, justFolderSizes, dryRun and justFolders without
  destination writes, then selected-folder/subfolder transfer in both directions.
- A 6 MiB attachment, complete-message SHA-256, flags and INTERNALDATE matched;
  repeats copied zero messages. Cancellation during native imapsync recovered
  with an exact repeat; worker SIGKILL recovery completed on attempt 2 and its
  repeat also copied zero messages.
- Final checks passed: original INBOX/source fixtures unchanged, guest ownership
  isolation, SQLite integrity, zero active jobs, zero credential envelopes and
  no plaintext replacement password in DB/WAL/SHM or inspected service logs.
  Synthetic fixture prefix was retained for manual cleanup; no cleanup password
  is recorded here. VM staging remains healthy and private.
- This closes the real-mail technical acceptance gate for this image. It does
  not authorize public exposure, production DNS, strict mirror or off-site
  backup. The earlier PTY echo incident is documented above; no mailbox password
  should be reused.

PR #27 is now merged into `main` as `eebc6659bb9bd5d9605b634fd047f56584d4d5a3`.

Next two technical steps: (1) apply the reviewed closed-pilot profile to the
private VM through the transactional staging update and rerun non-mail health
checks; (2) choose the off-site provider/retention policy and perform one real
encrypted upload/restore. Keep website/frontend changes with Claude.

## Closed-pilot admission profile (ops/pilot-gates)

- The staging Compose override now pins one concurrent migration, one active
  migration per guest, 32 queued/retained API jobs, 60 requests per guest
  session per minute and 240 requests per direct client IP per minute.
- The API already enforced these independent session and IP windows; a focused
  regression test now proves the direct-IP window returns `429` with
  `Retry-After` after the bounded allowance. This is an application cap, not a
  substitute for a future reverse-proxy rate limit.
- The profile is repository-defined and locally checked; the currently running
  VM remains on the previously deployed image/config until this PR is reviewed
  and applied through the staging update procedure. No public traffic was
  enabled.

## Closed-pilot limits and encrypted backup drill (2026-09-14)

- The focused API regression test passed for the direct-IP window, and an
  isolated demo container returned `429` with `Retry-After` after the bounded
  guest-session allowance. The WSL Python harness passed 49 tests with one
  expected age-tool skip; the pinned Docker builder also passed all Go tests
  including the new API test.
- The encrypted metadata drill used age 1.3.2 and fresh Docker volumes. It
  created a paired SQLite snapshot only after draining writers, rejected both
  truncation and byte corruption, encrypted and committed the pair, downloaded
  and decrypted it, validated hashes/integrity, restored empty volumes, proved
  owner isolation and confirmed that a terminal job was not replayed.
- The drill retained only synthetic stopped labs and temporary backup material
  outside Git; no mailbox credentials or message content were used. Its local
  object store models the upload/commit/download protocol and is **not** an
  off-site provider upload. Provider selection, retention and an actual
  off-site restore remain deployment gates.

## Closed VM update after native progress counters (ops/progress-stage-load)

- PR #26 was merged as `3ab2b71bf3d42ae0573c25b4c82e6f146d29a19c`; the exact
  source archive was transferred to the closed Ubuntu VM and its SHA-256 matched
  on both machines. The image `staging-3ab2b71` built successfully, including
  the real imapsync TLS verification stage.
- The staging updater created and validated paired snapshot
  `pre-3ab2b71bf3d4-20260913T211250Z`, atomically switched the immutable pin from
  the previous image to `sha256:bb696a8a2cc9f3b89d1690842f6d75d45e7bc2620729e5a59d64039a62df2805`,
  and reported healthy readiness. Both API and worker remain on the new image;
  the previous digest remains the rollback target.
- Closed-stage verifier passed: non-root/read-only/capability/resource limits,
  private worker and API exposure, remote-worker health, secure guest session,
  CSRF, Host/SSRF checks, egress denials for metadata/bridge/NAT/arbitrary HTTPS,
  and certificate-verified TLS to `box.cekomcelik.com` and `box.arc-trading.com`.
  No mailbox credentials, jobs or messages were used in this verification.
- Owner requested teaching mode. `AGENTS.md` now instructs the agent to explain
  changes and evidence in plain Russian for an administrator, keep MVP stages
  explicit, and retain only risk-driven bounded load checks. Website/frontend
  remains Claude's scope.

Next two technical steps: (1) use the deployed image for one explicitly supplied
  secret-mechanism real-mail acceptance (selected folders, counters, repeat,
  cancel and worker restart), without storing credentials in chat or shell
  history; (2) decide the closed-pilot admission/rate limits from that evidence,
  then schedule a reversible off-site encrypted metadata backup drill. Public
  access, production DNS and website work remain outside this agent's scope.

## Backend native progress counters (feature/backend-progress-counters)

- Safely fast-forwarded main to `8701fed`; PRs #22/#23/#24 are merged, no open
  PR remained, and both main push workflows passed for that exact SHA.
- Added optional native `totalMessages`, `remainingMessages`, `totalBytes` and
  `etaSeconds` to events and job views. Unknown values remain omitted, observed
  zero survives JSON, and `countersUpdated` explicitly replaces/clears observations.
  New attempts reset counters; terminal views clear ETA without inventing zero
  remaining messages. Bounded worker event retention preserves observations.
- Corrected the proposal below: native ETA is still an estimate, and whole-mailbox
  quota inventory must not masquerade as selected-transfer size. `totalBytes`
  comes from native Host1 inventory for this run, not quota admission. No extra
  mailbox login/inventory or website/frontend modification was introduced.
- Tests cover native formats/overflow/zero, long log tails, reader isolation,
  SQLite reopen, encrypted worker HTTP transport with trimmed history and service
  restart, guest ownership and SSE/GET serialization. Full Go tests and vet pass
  on Windows; Python harness checks in WSL: 48 passed, one expected skip (age
  unavailable). All six SDK tests pass. CI status belongs to the exact pushed SHA.
- No test VM update, real mailbox mutation, public deployment or release was
  performed. Browser acceptance over same-origin HTTPS remains an open gate;
  off-site backups remain deferred by the owner.

Next two technical steps: (1) review/merge the counter PR after exact-head CI,
then update the closed test VM with the reviewed image and transactional rollback;
(2) run a bounded real-mail API/worker acceptance on that image (selected folders,
native counters, repeat/cancel/restart), retaining the separate browser gate for
when website integration resumes. Do not add paid accounts or widen public access
as part of this slice.

## Competitor review (MailJerry) — what falls to the backend

The owner reviewed mailjerry.com and approved the feature list below. The
website side is taken care of here (provider presets in the form, provider
landing pages, quickstart tiles); these items are backend work and are listed
so they are not lost:

- **Background transfer that survives the closed tab.** The job already runs
  server-side; what is missing for the user is a way back to it — a list of the
  guest's jobs is in the API (`GET /api/jobs`), but a job started in another
  tab cannot be found without its ID.
- **Re-sync and scheduled sync.** Run the same pair again, on demand or on a
  schedule, without re-entering credentials. Needs stored (encrypted)
  endpoints, which is a product decision, not a UI one.
- **Backup mode** — periodic one-way sync into a target mailbox.
- **Date-range migration.** imapsync supports it; the API has no field for it,
  and the UI cannot offer what the API will not accept.
- **Rate limiting** per job, to stay under provider throttling.
- **Bulk migration from CSV** — many mailboxes in one run, for the business
  tier.

Also still open from the site side: exposing `totalMessages`,
`remainingMessages`, `totalBytes` and `etaSeconds` in the job view (see the
request above) — with them the console stops showing computed estimates.

## Request to the backend: expose the counters imapsync already prints

Addressed by the backend slice above, with the inventory/ETA corrections noted.

The workspace now shows elapsed time, measured transfer rate and a remaining
estimate, all computed in the browser from `startedAt` plus the `transferred`
and `bytes` counters. They are marked with `≈` because they are arithmetic,
not data from the API.

They can stop being estimates without any new IMAP work:
`internal/migrator/progress.go` already parses `Host1 Nb messages:` into
`progress.totalMessages` and the `ETA: ... N/M msgs left` line into
remaining/total, and `internal/migrator/estimate.go` already knows the whole
source size in bytes and messages (it logs `Entire source: N bytes, M messages,
K folders`). None of that reaches `migrator.Event` or `jobs.View`, so the UI
cannot show it.

Adding these optional fields to the event and the job view would let the
workspace display exact values instead of computed ones (each still optional,
absent meaning unknown — the UI already treats a missing field that way):

- `totalMessages` and `remainingMessages` — from the ETA line already parsed.
- `totalBytes` — from the admission estimate already computed.
- `etaSeconds` — imapsync prints it; currently discarded.

No frontend change is required to keep working if these never arrive: the
estimates simply stay estimates. Website side does not touch `internal/`.

## Workspace wired to the guest client (website side)

`web/lib/workspace.ts` now talks to the backend only through
`sdk/guest-client.mjs`, per `docs/GUEST-INTEGRATION.md`. Every blocker listed
in that document is addressed:

- The session is awaited inside the client before any POST; the page no longer
  fires requests with an empty CSRF token.
- Named `snapshot` and `migration` events are consumed through `client.watch`;
  `finished` is treated as terminal-but-unknown and the authoritative job view
  decides between completed, failed and cancelled.
- Errors are read as `{error:{code,message}}` and mapped to RU/EN/UK strings;
  429, 503 and 403 get their own wording. Server text and folder names are put
  into `textContent`, never `innerHTML`.
- `start` sends the full request: both endpoints, `syncFlags`/`preserveDates`,
  the selected run mode, the selected folder names and `destinationSubfolder`.
  Strict mirror still requires both flags and the two UI confirmations, and the
  confirmation is cleared when either endpoint changes.
- Mock data is gone. The folder list is fetched from the user's own source
  server and shows names only — no invented sizes or message counts. The
  monitor shows progress, transferred, skipped and bytes, plus phase and
  current folder; the fabricated speed and ETA tiles were removed, because the
  API has no such fields.
- Cancellation is a request, not a fact: the button shows «Останавливаем…» and
  the stream keeps running until the view is terminal.
- Only the job ID is stored, in `sessionStorage`. After a reload the page calls
  `client.get(id)` and re-opens the stream; a 404 clears the ID and says the job
  is gone instead of claiming success. Passwords are never stored and
  `POST /api/jobs` is never replayed.

Verified in headless Chromium against a mock API that follows the contract
(session, test, folders, 202 + job view, named SSE events, cancel, 404):
check, folder discovery, partial selection reaching the request payload, live
progress, reload while running, cancellation to a terminal state, a server
error message rendered as text, and no credentials in browser storage. The
GitHub Pages build makes no `/api/*` request at all and keeps the network
buttons disabled.

Not done here and still open: one real disposable-mailbox transfer over the
same HTTPS origin on the VM. That needs the API and the site on one origin, so
it belongs to the backend side.

## Guest UI integration slice (feature/guest-transfer-contract)

Owner deferred off-site backup work and approved moving to a usable migration
flow. PR #20 is merged and its updater was installed on the VM with matching
SHA-256; current task is based on main 370bf69. Existing backend supports guest
sessions, connection/folder discovery, quota admission, jobs, ownership, SSE,
cancellation and retrieval after reload. Do not rebuild those features.

- Added `sdk/guest-client.mjs`: independent same-origin API transport for Claude,
  awaited CSRF bootstrap, actual nested errors, named snapshot/migration events,
  cursor deduplication/reset, authoritative terminal status and observable stop
  failures. It never stores credentials or automatically retries POSTs.
- Six focused Node tests pass: concurrent CSRF bootstrap, failure/no replay,
  SSE snapshots/gaps, cancelled completion, lost ownership/refresh and stop
  rejection. Added the client tests to CI. Full checks depend on the pushed SHA.
- `docs/GUEST-INTEGRATION.md` records exact API usage and concrete existing
  frontend blockers: unnamed SSE handler, lost options, mock folder totals/ETA,
  nested error parsing, premature stop and missing reload recovery. Claude owns
  wiring the module into the UI; website source was not edited.
- Limitations: no standalone structured size-estimate API; quota admission
  occurs in normal worker jobs. Lost start acknowledgement has no client
  idempotency key: inspect owned jobs instead of blindly replaying. Browser
  end-to-end transfer is still pending UI integration and same-origin HTTPS.

Next: (1) Claude connects the workspace using the integration contract;
(2) run one complete real-browser disposable-mail transfer with reload/cancel
and visible failure handling, then prepare the closed pilot release. Do not
claim that transport unit tests alone complete this browser acceptance gate.

## Live transactional update to current main

- PR #17 was merged and post-merge CI passed. Current main
  `b7f765a16a0b5b419d96a5931ad0fb68874758d2` also passed both push workflows.
  An exact `git archive` was hashed before transfer and built on the closed VM;
  Go tests and the real imapsync TLS/STARTTLS matrix passed during the image
  build. The resulting `staging-b7f765a` image is pinned as
  `sha256:6f937d90133c94d8c1fc5639c4a6b0c31f385272b036d143fff68ab2b24801de`.
- The merged transactional updater was used for the first live update. Its
  initial attempt refused before downtime because `/var/backups/movemailbox`
  was mode 0755. The verified root-owned directory was restricted to 0700; the
  service and old image remained untouched until that precondition passed.
- The successful run stopped both writers, created and validated root-only
  snapshot `pre-b7f765a16a0b-20260913T123729Z`, atomically changed the image
  pin and required both exact-image health checks plus readiness. The former
  digest and earlier validated snapshot remain available for rollback.
- Post-update health reports version `staging-b7f765a`, remote-worker execution,
  healthy SQLite and HTTP 200/no-store readiness. The private verifier passed
  isolation/resources, guest/CSRF/Host/SSRF, all egress denials and verified TLS
  to both authorized IMAP servers without credentials or jobs. State remains
  24 completed, 2 cancelled, zero active jobs and zero envelopes; API retention
  has independently reduced retained snapshots to 13, which is permitted.
- Windows `git archive` exposed a packaging edge: executable Python files with
  `text=auto` were exported with CRLF and failed direct shebang execution even
  though `python3 file.py` worked. This branch pins Python and shell files to LF
  in `.gitattributes`, and snapshot creation now normalizes backup databases to
  DELETE journal mode so validated backups contain no misleading empty WAL/SHM
  sidecars. The installed updater was replaced with an LF-identical executable
  and its direct `--help` invocation passed.
- No real-mail login, message mutation, strict mirror, public exposure,
  production deployment or off-site upload was performed. Website source was
  not edited; the deployed image merely contains the already-merged current
  main website maintained by Claude.

### Next two technical steps

1. Obtain exact-head CI and review/merge this packaging/snapshot correction;
   then install that exact merged updater on the closed VM.
2. Select an off-site object store and provide scoped write/read credentials so
   the age-sealed pair can be uploaded, retrieved and restored into isolated
   empty storage with measured RPO/RTO and retention/versioning evidence.

## WAL-safe updater and full reboot acceptance

- Added `scripts/staging_update.py`, a staging-only transactional updater. It
  resolves local tags to immutable image IDs, requires the rollback image,
  stops both writers, snapshots both SQLite stores through the Backup API,
  rejects active/enveloped/inconsistent pairs, atomically updates the root-only
  image pin and requires both exact-image health checks plus `/api/ready`.
- Failed updates retain a diagnostic snapshot and restore the previously
  validated pair after removing failed-image WAL/SHM sidecars; the old image,
  volumes and backups are never deleted. Tests cover committed state living in
  WAL, active-state rejection, corrupt-pair rejection before overwrite,
  sidecar-safe restore and the automatic image/database rollback sequence.
- The closed test VM completed a full reboot. Boot ID changed from
  `4d98986c-ae1d-4e5c-9381-f3a3a0e3474e` to
  `9741c808-5bd8-4269-88e2-fe6deb218dad`. Monotonic activation evidence was
  egress `2960444`, Docker `5281745`, stage `5689752`; Docker also reports the
  egress unit in both `Requires` and `After`.
- After reboot both containers were healthy on exact digest
  `sha256:07761ebafcdb3fccce8ba420f1be2e47aa5508a5fae2730ed65360ae5e0f1e7f`.
  The full private verifier passed resource/isolation, guest/CSRF/Host/SSRF,
  egress-denial and verified TLS checks to both authorized IMAP hosts without
  logging in or creating a job. Readiness returned HTTP 200/no-store; storage
  remained 24 completed, 2 cancelled, zero active jobs and zero envelopes.
- Local WSL verification: 49 Python tests passed except the expected `age`
  integration skip because that binary is not installed there; documentation
  checks and exact-head CI must be checked after push. Website/frontend files
  were not modified. No mailbox content, strict mirror, public exposure,
  off-site upload, production deployment or platform host was touched.

### Next two technical steps

1. Obtain green CI for the exact PR head, review/merge PR #17 when authorized,
   then use only that merged updater for the next reviewed staging image.
2. After the owner selects an object store and scoped credentials, seal, upload,
   retrieve and restore the database pair into isolated empty storage; record
   checksum, retention/versioning and measured RPO/RTO.

## Active technical task: closed-stage deployment of merged main

- PRs #13/#15 were green and merged. Exact main `bc80040` passed full CI.
  Claude owns website/frontend/SEO; no frontend source was edited in this task.
- Built and deployed version `staging-bc80040`, image digest
  `sha256:07761ebafcdb3fccce8ba420f1be2e47aa5508a5fae2730ed65360ae5e0f1e7f`.
  The former digest `sha256:15d062fa52b8d9bb3e3cdea83045e4481ae72eb7476be87087404ccaafd476b3`
  remains for rollback. Both containers are healthy; remote worker, SQLite and
  `/api/ready` HTTP 200/no-store passed.
- Before deployment: zero active jobs/envelopes. A stopped paired rollback
  snapshot `pre-bc80040-20260912T181033Z`, made with SQLite Backup API, passed
  checksums, integrity, terminal-queue and paired-status validation. It is local
  to the VM, not an encrypted off-site backup.
- A prior plain `.db` copy was correctly rejected because current worker state
  remained in WAL. It is retained root-only as
  `rejected-pre-bc80040-20260912T180936Z` and must never be restored. Service
  stayed on the old image until the valid snapshot existed.
- Post-deploy private checks passed: isolation/resources, loopback API, private
  worker, guest cookie/CSRF/Host/SSRF, nftables egress and verified IMAP TLS to
  both authorized Mail-in-a-Box hosts.
- A new 13-job real-mail pilot passed: preflights made no destination writes;
  folder hierarchy/subfolder, both directions, a 6 MiB attachment, exact SHA-256,
  flags and INTERNALDATE, zero-copy repeats, cancel recovery and worker SIGKILL
  recovery. Source/INBOXes stayed unchanged; guest isolation/SQLite integrity
  passed; final state is 24 completed, 2 cancelled, zero active/envelopes, and no
  plaintext test password in inspected DB/WAL/SHM/logs. Retained fixture prefix:
  `MoveMailbox-Stage-73f998de0f3e`.
- No strict mirror, mail deletion, public exposure, VM reboot, off-site upload or
  production deployment was performed.

### Previous next steps (now superseded above)

1. Implement and test a reusable WAL-aware staging snapshot/update/rollback
   command; then perform full VM reboot acceptance with console fallback.
2. After the owner selects an object store and scoped credentials, seal, upload,
   retrieve and restore the pair into isolated empty storage; record checksum,
   retention/versioning and measured RPO/RTO.

## Integration of technical PRs #13 and #15

The owner authorized merging both technical PRs after green CI. PR #13 now
incorporates PR #15's reviewed backend branch so the handoff conflict is resolved
without losing either work record. Merge #15 first, then #13 after its own exact
head checks pass. Inspect GitHub state before doing anything: if both are merged,
fast-forward local main and start the next technical branch from it. Never merge
Claude's website PR #14 as part of this authorization.

Claude owns website/frontend/design/content/SEO; this agent owns the utility,
backend, workers, tests and test VM. The next technical stages are deployment of
the tested image to the closed VM with rollback and disposable-mail acceptance,
then real encrypted off-site restore using an owner-designated destination.
The records below preserve earlier evidence, not current checkout instructions.

## Completed real-mail acceptance record (PR #13)

- Historical `test/private-staging-mail` pilot was based on main `3889632`. PR #11 is already
  merged. This new technical branch is independent of the public website PR #12
  (`web/github-pages-seo`); inspect both PR states after fetching all refs.
- Owner explicitly resumed the previously cancelled mailbox tests. A real
  Mail-in-a-Box pilot passed on the deployed API/worker image `staging-be9af16`.
  No Go/application code or deployment configuration changed.
- Added `scripts/smoke-private-staging-mail.py`: bounded stdin credentials,
  fixed loopback guest API, selected synthetic folders, 6 MiB attachment,
  preflight modes, bidirectional copies and repeats, guest isolation,
  cancellation and opt-in worker SIGKILL with exclusive-active-job guard.
- All 13 real jobs reached expected terminal states. Copy verification compares
  complete-message SHA-256, flags and INTERNALDATE. Repeats copied zero messages;
  original INBOXes and source fixture stayed unchanged. Crash recovery used two
  attempts for the same job. SQLite integrity and terminal envelope cleanup
  passed; raw mailbox passwords absent from inspected DB/WAL/SHM and service logs.
- Six new offline guard tests passed. WSL suite: 41 passed, one age integration
  test skipped because age/age-keygen are unavailable in that WSL environment.
  Consult the current PR's CI for pinned age integration and Go/Docker checks;
  a previous branch's green CI is not proof for this branch.
- Post-pilot harness review also added a restart attempt when the Docker kill
  command errors/times out; two offline tests cover both success and failure
  paths. This cleanup change was not a second live-mail run.
- Test scripts were staged temporarily on the VM; credentials were supplied
  through SSH stdin after hidden local input. No credential file was created.
  Synthetic folders remain for inspection; both deployed services are healthy.
  Details, job IDs and limitations: [pilot record](PILOT.md).
- Next two technical steps: (1) encrypted off-host backup and independent restore
  using an owner-designated destination; (2) VM reboot acceptance and readiness
  monitoring/retention checks. Separate future scope: paid identity/entitlements.
- Website DNS/HTTPS and all 30 sitemap pages were verified on September 12;
  source and deployment checker are in PR #12. Search-engine ownership records
  and sitemap submission are still pending with the owner. Do not lose the
  website branch when continuing technical work on another computer.

## Backend hardening record (PR #15, 2026-09-12)

This section supersedes the historical branch/PR and cancelled-test directions
below. Website/frontend/design/content/SEO now belong to Claude, per the owner.
This agent owns the migration utility, API/backend, worker, technical tests and
test VM. No frontend files were changed in this task; see `AGENTS.md`.

- Active branch: `feature/backend-mvp-hardening`, based on current main
  `8744a68` after PR #12 was merged. Technical changes are in
  [PR #15](https://github.com/Anton-Babaskin/MoveMailbox/pull/15); do not merge
  Claude's separate website branch into it. Inspect current PR state and CI
  for the exact head before continuing on another computer.
- Previous real-mail pilot is independently recorded in
  [PR #13](https://github.com/Anton-Babaskin/MoveMailbox/pull/13), branch
  `test/private-staging-mail`, head `ab29f5f`. Its 13 completed real-mail jobs
  and CI evidence are not another live-mail run in this task. That PR remains
  separately reviewable; preserve its test harness/evidence when merging.
- Stage 1: API and worker service reject invalid typed environment settings
  before listeners/storage/log creation. Explicit numeric limits/durations
  must be positive; empty values retain defaults. Subprocess tests exercise
  both real entry points and check that errors omit supplied values.
- Stage 2: `/api/ready` returns 200/503 from configured engine availability,
  observed history-store health and manager lifecycle. `/api/health` remains
  compatible. Probes create no guest session; Host/security guards remain.
  Readiness is not a capacity reservation or a disk-space forecast.
- Stage 3: initial SSE snapshots establish a reconnect cursor; reconnect headers
  flush without waiting for another event. Retention/future-cursor gaps receive
  an owned snapshot, with already represented events suppressed. Unauthorized
  guests still receive 404. See [API integration contract](BACKEND-OPERATIONS.md)
  for Claude; this does not implement or validate browser integration.
- Verification of implementation commit `5cb88f8`: `go test -race ./...`,
  `go vet ./...`, clean gofmt output, and 20 repeated SSE/readiness/durable-save
  test runs passed in the pinned Go 1.27 builder on the test VM, network disabled
  and resources bounded. Windows Go was not used.
- Extended process-level demo smoke passed inside a separate isolated container:
  readiness 200/503/200 across worker loss/recovery, API liveness retained,
  API restart/reconnect, worker retry, 954 simulated messages, strict-mirror
  non-replay, ownership, cancellation and no plaintext in inspected DB/WAL/logs.
  This is synthetic, not a new real-IMAP acceptance test. Token-rotation readiness
  assertions were added to the existing Docker CI drill; check CI before claiming
  that Docker variant passed for the current head.
- WSL Python suite: 36 tests, 35 passed and one age-dependent test skipped
  (age absent locally). Documentation link/artwork checker passed. CI installs
  age and runs the full suite, vulnerability scan, five cross-builds and Docker
  recovery/rotation/backup/ENOSPC drills; its final result is not presumed here.
- Running staging API/worker, deployed image, firewall and secrets were not
  modified or restarted. No website deployment, mailbox mutation, merge or
  release. Unrelated local archives/logs remain outside Git; credentials and
  runtimes are not synchronized between computers.

### Next two technical steps

Owner subsequently authorized merging PRs #13 and #15 after checking them; do
not merge Claude's PR #14. Recheck actual GitHub state on resume and use updated
main once both technical PRs are merged.

CI on `edb9707` exposed a pre-existing worker shutdown race before Migrate:
ordinary leased work was permanently failed if service cancellation arrived
after envelope opening but before execution. The fix releases that lease and
requeues unstarted ordinary work without consuming an attempt; strict mirror,
deadline failure and explicit cancellation remain fail-closed. Added four
deterministic policy cases (50 repetitions passed), then 200 repetitions of the
actual service-restart test passed, plus the full race suite and vet in the
isolated builder. The earlier red Docker run must not be called green; inspect
the CI result for the new head that includes this correction.

1. After reviewing/merging the technical PRs and checking their exact green CI,
   deploy an immutable tested image to the closed test VM with a rollback image
   retained. Validate readiness and reconnect behavior against that deployed
   API/worker and repeat the authorized disposable-mail acceptance harness.
2. Perform an actual encrypted off-site backup/restore into isolated empty
   storage, including missing/corrupt objects and recovery-time evidence. This
   requires the owner's selected off-site destination and scoped credentials;
   a local archive drill is not off-site validation.

## Previous task: public static website (PR #12 merged)

### Калькулятор и маршруты приведены к проверенным цифрам — 2026-09-13 (website)

- После правки статей сайт противоречил сам себе: в блоге написано, что
  Microsoft порогов не публикует, а калькулятор на `/pricing` показывал точные
  «~0.5 ГБ / час». Теперь у каждой цифры видно основание: чип
  «документировано» у задокументированных лимитов Gmail и «оценка» у остальных.
  Формулировка на маршруте `microsoft-365-to-gmail` приведена к тому же виду.
- **В калькулятор добавлен приёмник.** Раньше спрашивался только источник, и
  расчёт переноса в Gmail врал впятеро: Gmail отдаёт 2500 МБ в сутки, а
  принимает 500 — оба числа задокументированы. Теперь скорость считается как
  минимум из двух сторон, в примечании названо узкое место, а в тёмной панели
  две полосы показывают разрыв: ящик на 12 ГБ из Gmail в свой сервер — 4 дня
  22 часа, он же в Gmail — 24 дня 9 часов.
- **Семь маршрутов, ведущих в Gmail** (`outlook-to-gmail`, `microsoft-365-to-gmail`,
  `yandex-to-gmail`, `icloud-to-gmail`, `yahoo-to-gmail`, `cpanel-to-gmail`,
  `exchange-to-google-workspace`), получили первым пунктом «граблей» этот лимит
  на трёх языках. Раньше самый значимый для планирования факт на самых
  коммерческих страницах не упоминался вовсе.
- Проверено: сборка, `check-export` — 129 URL и целый 404.html, восемь страниц
  в браузере (включая `/en/pricing/` и `/uk/pricing/`) — ноль ошибок в консоли
  и ноль горизонтальной прокрутки; калькулятор проверен кликами в трёх
  сочетаниях сторон; светлая и тёмная тема, мобильная ширина.

### Дизайн: переключатель языка, строка запуска, эффекты — 2026-09-12 (website)

- **Переключатель языка был сломан**, а не просто некрасив: CSS стилизовал
  `.seg button`, а разметка после слияния рендерит ссылки — три языка слипались
  в «RUENUK». Селекторы покрывают оба варианта, control получил активную
  пилюлю, ховер и фокус-кольцо; мобильный вариант починен так же.
- **Язык браузера: предложение вместо перенаправления.** Сначала было сделано
  автоперенаправление (`public/lang.js`), затем переделано на подсказку —
  `components/lang-suggest.tsx`. Причина: автоматический редирект по языку
  ломает две вещи сразу — человек теряет адрес, который ему прислали, а краулер
  получает все языковые версии по одному адресу вопреки hreflang; Search Central
  прямо советует не перенаправлять. Теперь страница остаётся той, что запросили,
  а внизу слева один раз появляется карточка на языке предложения: «Switch to
  English» или «Залишитись російською». Выбор пишется в `mm.lang` и больше не
  спрашивается; клик по переключателю языка в шапке считается тем же выбором.
  На сервере компонент не рендерит ничего — статический экспорт один на всех.
  Проверено: en → баннер на английском, uk → на украинском, ru и de → без
  баннера, на `/en/...` баннера нет, на статье предлагается та же статья, после
  отказа баннер не возвращается; светлая и тёмная тема, мобильная ширина.
- **Строка запуска** была флекс-строкой с прижатыми вправо кнопками разной
  высоты. Стала сеткой: гарантии слева, пара кнопок справа единым блоком
  фиксированной ширины (одной высоты 48px, «Остановить» 150px), на узком
  экране — в столбец. Ширина блока не зависит от длины подписи, поэтому вид
  одинаковый на трёх языках.
- **Секция «как проходит перенос»** из двух плоских списков стала карточками:
  у шагов сквозная линия, которая прочерчивается по мере прокрутки, и медальоны,
  зажигающиеся, когда линия до них дошла; у гарантий — иконка на мягкой
  подложке. Ховер приподнимает карточку.
- **Раскрытие при прокрутке стало разным по типу блока**: карточки выезжают
  снизу волной (задержка внутри группы), колонки — навстречу друг другу,
  крупные полотна проявляются шторкой с расфокусом, бейджи подрастают.
  Всё выключается системным «уменьшить движение», а элемент без скрипта
  остаётся видимым: прятать контент за анимацией нельзя.
- **Страница 404 чинилась дважды.** Сначала обнаружилось, что в `404.html`
  два тега `<html>`: корневого layout у проекта нет (их два, по одному на
  языковое дерево), и Next добавлял not-found собственную обёртку поверх нашей.
  Браузер второй тег выбрасывает, React при гидратации видел не своё дерево и
  падал с ошибкой 418. Решение — `app/global-not-found.tsx` и флаг
  `experimental.globalNotFound`: страница рендерит документ сама. Флаг
  экспериментальный, поэтому инвариант закреплён в `check-export`: ровно один
  тег `<html>` и обязательный `lang` — если Next снова начнёт оборачивать
  страницу, упадёт сборка, а не живой сайт. Заодно снят
  предзапрос ссылок переключателя языка (`prefetch={false}`) — он тянул
  RSC-пейлоады других языков на каждой странице и несуществующий адрес на 404.
- Проверено: сборка 140 маршрутов, `check-export` — 129 URL, ноль скачков
  уровня заголовков, headless Chromium по одиннадцати страницам (включая
  `/en/`, `/uk/` и 404) — ноль ошибок в консоли и ноль горизонтальной
  прокрутки; светлая и тёмная тема, ширины 390/768/1400 — вёрстка цела.

### Бэклог сайта закрыт на три пункта — 2026-09-12 (website/SEO scope)

- **Переключатель языка на 404** вёл на `/en/404.html` и `/uk/404.html`, которых
  нет. У битого адреса нет версии в другом языке, поэтому на 404 переключатель
  ведёт на главную соответствующего языка (флаг `notFound` в `SiteShell` и
  `SiteHeader`). Проверено в браузере: на 404 ссылки `/`, `/en/`, `/uk/`,
  на обычных страницах прежнее поведение, ошибочных запросов больше нет.
- **Цифры провайдеров перепроверены по первоисточникам.** Подтвердилось:
  Gmail — 2500 МБ в сутки на скачивание по IMAP. Нашлось то, чего в статье не
  было: у Gmail есть второй порог, 500 МБ в сутки на загрузку, то есть перенос
  В Gmail примерно впятеро медленнее, чем ИЗ него. Не подтвердилось: «Exchange
  около 0.5 ГБ в час» и «iCloud режет число сессий» — Microsoft и Apple таких
  порогов не публикуют, формулировки убраны. Вместо них документированные
  факты: Microsoft 365 не переносит письма больше 35 МБ и папки со слэшем в
  имени, у iCloud предельный размер письма 20 МБ. Правки в трёх статьях
  (`how-long-migration-takes`, `folder-separators`, `verify-migration`) на трёх
  языках, с указанием источника в тексте.
  Источники: Google Workspace Admin Help (Gmail bandwidth limits), Microsoft
  Learn (Tips for optimizing IMAP migrations), Apple Support 102198.
- **Правовые страницы.** Два плейсхолдера из пяти закрыты проверяемыми фактами:
  аналитики и сторонних запросов на сайте нет (в экспорте ноль обращений к
  чужим доменам), хостинг — GitHub Pages, платёжный провайдер не подключён;
  оплата не принимается, поэтому условия возврата описаны честно — они появятся
  до запуска первого платного тарифа. Осталось три пункта, которые может
  заполнить только владелец: оператор (юрлицо или ИП и адрес), контактный email
  и предел ответственности с применимым правом. Страницы остаются под
  `noindex`, пока эти три не заполнены.
- **Страж плейсхолдеров** добавлен в `scripts/check-export.mjs`: если страница
  попала в sitemap и содержит `{{…}}`, проверка падает. Это защита от шага,
  когда с правовых страниц снимут `noindex`, не подставив реквизиты. Проверен в
  обе стороны: на подсунутом плейсхолдере падает, на чистом экспорте проходит.

### Аудит сайта после публикации — 2026-09-12 (website/SEO scope)

- Прогнал аудит живого сайта и экспорта, починил четыре найденные вещи.
  Код продукта не изменялся; правки только в `web/`.
- **Страница 404 была дефолтной страницей Next**: английский текст, без
  `<html lang>`, без шапки и футера, одна ссылка. Любая битая внешняя ссылка
  или устаревший URL из выдачи упирались в белую страницу. Теперь это обычная
  страница сайта (`web/app/not-found.tsx`) с навигацией и пятью разделами;
  язык подставляется на клиенте по префиксу адреса, потому что статический
  экспорт кладёт один `404.html` на все три языка. Стоит `noindex`.
- **`og.png` весил 1094 КБ** при 1731×909 и объявлялся как 1735×909 — ширина
  в метаданных была неверной. Пережат в 1200×630 (стандарт превью) палитровым
  PNG: 227 КБ, −79%, без видимой потери качества; размеры в `lib/seo.ts`
  приведены к факту.
- **`lastmod` в карте сайта был датой сборки**: после каждого деплоя все 129
  URL объявляли себя изменёнными. Теперь дата привязана к содержимому —
  у записей блога своя дата публикации, у остальных страниц константа
  `CONTENT_UPDATED`, которую двигают вместе с правкой текстов.
- **Доступность**: 109 декоративных иконок (`<svg><use href="#…"/></svg>`)
  получили `aria-hidden="true"` — скринридер объявлял их как графику без
  имени. Исправлены пропуски уровней заголовков на `/blog`, `/routes`,
  `/pricing` и `/download`: секции с пропом `pageTitle` дают странице `h1`,
  а карточки внутри оставались `h3`. Теперь уровень карточек зависит от того,
  заголовок какого уровня даёт секция. По всем 137 страницам экспорта: ноль
  пропусков уровня, ровно один `h1`, ноль иконок без подписи.
- Проверено: `npm run build` (140 маршрутов), `check-export` — 129 URL,
  `npm audit` — 0 уязвимостей, headless Chromium по шести страницам — ноль
  ошибок в консоли, скриншоты `/pricing`, `/download`, `/blog`, `/routes`
  и 404 — вёрстка не изменилась. `go build`, `go vet`, `check-docs` — зелёные.
- Осталось в бэклоге: на странице 404 переключатель языка в шапке ведёт на
  `/en/404.html` и `/uk/404.html`, которых нет, — две записи 404 в консоли.
  Вреда нет, но аккуратнее было бы вести на главную соответствующего языка.

### Блог, бекенд сайта и публикация — 2026-09-12 (website/SEO scope)

- **Опубликовано.** PR #14 смержен в main (`8188182`), workflow Pages выложил
  сайт. Живая проверка `npm run check:live` прошла: 129 страниц карты сайта,
  уникальные метаданные и canonical, валидный JSON-LD, 162 внутренних URL,
  noindex у черновиков, настоящая 404, поля пароля в предпросмотре отключены.
  Выборочно проверены 200 на `/`, `/en/`, `/uk/`, `/blog/` и страницах записей
  во всех трёх языках; BlogPosting и взаимные hreflang отдаются живым сайтом.

- Владелец передал в эту зону ответственности и бекенд сайта: монтирование
  статики, CSP, workflow и публикацию. Код продукта (`internal/migrator`,
  `internal/jobs`, `internal/worker`, `cmd/`) не изменялся.
- `internal/api/server.go`: сайт из `internal/web` смонтирован на «/» вместо
  `internal/webui` (пакет оставлен на релиз, но снят с роутера), удалена
  обслуживавшая его функция `staticHandler`.
- CSP сделан строже, чем предлагал `INTEGRATION.md`: вместо
  `script-src 'unsafe-inline'` хендлер сайта считает sha256 инлайн-скриптов и
  инлайн-стилей при старте из вшитой статики и дописывает хэши в `script-src`
  и `style-src`. Политика по-прежнему объявлена только в `securityHeaders`.
  Проверено в headless Chromium на собранном бинаре: ни одного нарушения CSP,
  интерактив живой.
- У вшитых файлов появился ETag (sha256 содержимого) и 304 на If-None-Match —
  это поведение раньше проверял `TestStaticAssetsUseETag` поверх `webui`; тест
  переехал в `internal/web` и расширен, в `internal/api` добавлены проверки
  приоритета `/api/*` и отсутствия `'unsafe-inline'` в script-src.
- Блог: двенадцать записей по `docs/seo/content-plan.md` (приоритеты 1-3 плюс
  доставляемость после переезда), каждая на трёх языках, с BlogPosting,
  хлебными крошками, FAQ-разметкой и внутренними ссылками на маршрут и на
  страницу ошибки. Мёртвых ссылок `href="#"` в экспорте не осталось.
- Sitemap вырос с 93 до 129 URL. По всему экспорту: 136 страниц, ноль дублей
  title и description, ноль внутренних ссылок без хвостового слэша, ноль битых
  внутренних ссылок, весь JSON-LD парсится.
- Ограничение: цифры лимитов провайдеров в статьях `how-long-migration-takes`
  и `app-passwords` — порядок величин, взятый из `content-plan.md` и опыта, а
  не результат живой проверки. Перед продвижением статей их стоит перепроверить.
- Docker-образ локально не собирался (Docker в среде нет); CI собирает.

### Website i18n release — 2026-09-12 (website/SEO scope only)

- Branch `claude/website-seo-scqzs2`, ответвлена от `main` `8744a68`. PR #12
  уже смержен, `web/github-pages-seo` полностью содержится в main, расхождений
  с origin нет. Работа ограничена сайтом и SEO: код продукта (Go-бекенд,
  `internal/api`, `internal/migrator`, worker) не изменялся.
- Каталог `web/` заменён целиком версией из архива владельца (не пофайловое
  слияние: структура изменилась — появились `content/`, `i18n/`, два корневых
  layout `app/(ru)` и `app/(intl)/[lang]`). Добавлены `internal/web/`
  (`go:embed` статики), `docs/seo/`, `Makefile`, `INTEGRATION.md`.
- Три языка: русский в корне, `/en`, `/uk`. 93 URL в sitemap, у каждой страницы
  взаимные hreflang и x-default на русскую версию. Адреса русских страниц не
  изменились, накопленный индекс не затронут. Новое: `/en/*`, `/uk/*`, `/blog/`.
- Сохранены решения прошлой ветки: хвостовые слэши, один `<h1>` на страницу,
  экранирование `<` в JSON-LD, честные формулировки предпросмотра, ссылки на
  `v0.4.0-preview`/`SECURITY.md`/`#readme`, отсутствие логотипов провайдеров,
  `CNAME` и `.nojekyll`.
- Регрессия слияния исправлена: пять ссылок в `components/sections/`
  (`brief`, `faq-short`, `workspace`) были захардкожены без слэша и без языка
  (в href стояла строка `/guides`), теперь идут через `href(lang, path)`. В экспорте не
  осталось ни одной внутренней ссылки без слэша.
- Сохранены решения репозитория поверх архива: Next 15.5.24 (в архиве 15.5.4),
  overrides postcss/sharp, скрипты `check`/`check:live`, workflow Pages с
  пинованными по SHA actions, Node 24.18.0, `npm ci --ignore-scripts` и
  `npm audit`. Из архивного workflow взят только флаг `NEXT_PUBLIC_STATIC_SITE=1`.
- `scripts/check-live.mjs` приведён к новой версии: блог больше не черновик
  (он индексируется), черновики проверяются во всех трёх языках, предпросмотр
  проверяется по `disabled` на полях пароля, а не по `fieldset disabled`.
- Проверено: `npm ci`, сборка со статическим флагом (104 страницы),
  `node scripts/check-export.mjs` — 93 URL, все существуют; `npm audit` — 0
  уязвимостей; по одному `<h1>` на всех 24 проверенных страницах; `<html lang>`
  и взаимные hreflang для ru/en/uk; headless Chromium по 9 страницам — ноль
  ошибок и предупреждений в консоли; интерактив жив (swap переносит значение,
  «Порт: вручную» показывает поле, поля пароля и кнопки запуска отключены).
  `go build ./...`, `go vet ./...`, `go test ./...` — зелёные.
- Docker: в существующий Dockerfile добавлены только стадия `web` и
  `COPY --from=web`, остальной файл не тронут; в `.dockerignore` дописаны
  четыре строки. Образ локально не собирался — Docker в этой среде нет.
- Не сделано намеренно (это бекенд продукта, за ним CODEX): правки
  `internal/api/server.go` из `INTEGRATION.md` — монтирование `web.Handler()`
  вместо `internal/webui` и `script-src 'self' 'unsafe-inline'` для inline-
  скриптов гидратации Next. Пока они не сделаны, сайт из бинаря не отдаётся;
  на GitHub Pages это не влияет.
- Открытый вопрос по контенту: три карточки на `/blog/` ведут на `href="#"`
  (так было и до слияния), при этом страница теперь индексируется. Нужно либо
  опубликовать посты, либо убрать мёртвые ссылки.
- Дальше: 1) ревью и мерж PR ветки `claude/website-seo-scqzs2` в `main`, после
  чего workflow Pages опубликует сайт (Settings → Pages источник должен быть
  **GitHub Actions**); 2) после публикации прогнать `npm run check:live` по
  живому домену и передать CODEX две правки `internal/api/server.go`.

### Public deployment verification — 2026-09-12

- Fetched all branches/tags; no new remote work or divergence. PR #12 is still
  open. CI for `064eecc` completed successfully, including Docker; it is not
  evidence for subsequent commits. Continue `web/github-pages-seo` until merged.
- DNS now resolves normally. GitHub Pages reports HTTPS enforced and an approved
  certificate for apex and www. Live checks confirmed HTTP/www redirects to
  HTTPS apex with deep paths preserved.
- Added `web/scripts/check-live.mjs` and `npm run check:live`: read-only public
  verification of 30 sitemap pages, unique metadata, canonical URLs, JSON-LD,
  74 internal URLs, draft noindex, real 404 and disabled preview credentials.
  The live check and existing local export check (1090 references) passed.
  No application/backend code changed; cancelled mailbox tests remain cancelled.
- Next: inspect CI on the current PR head and merge PR #12 when authorized;
  then remove the temporary site-branch deployment allowance. Obtain the owner's
  search-engine verification record and submit the sitemap after verification.
  The public checks do not establish indexing or rankings.

### Synchronization snapshot — 2026-09-11

- The requested live-mail test continuation was cancelled; no mailbox login,
  migration or deletion was started in this session.
- Mailbox credentials are not stored in GitHub, the VM configuration or the
  handoff. Generated service secrets do exist in protected VM configuration;
  they are intentionally excluded from Git. A later mailbox pilot needs
  explicitly authorized runtime inputs.
- `web/github-pages-seo` is synchronized with `origin/web/github-pages-seo`;
  PR #12 remains open with its required checks green. No release or merge was
  performed in this sync step.

- Branch `web/github-pages-seo`, synchronized with main `3889632`. User requested public
  website publishing on GitHub Pages with movemailbox.com; deployment from this
  branch is authorized, but no backend PR merge or release is implied.
- Imported the owner's Next.js website into `web/`; preserved the framework,
  stylesheet and design. Did not import replacement Dockerfile, Go handlers or
  permissive CSP instructions. Backend and Proxmox were not modified.
- Public Pages is a documentation/product preview, not an online migration
  backend. Server-rendered disabled fieldset prevents credential entry; its API
  adapter is retained but not imported/initialized. No payment collection.
- Static export: 30 sitemap URLs, trailing-slash directory routes, matching
  canonical links, unique titles/descriptions and h1 headings, valid JSON-LD.
  Removed nonexistent-language hreflang, fake health status and open-source
  license claim; corrected missing assets and preview download links.
- Blog/legal drafts have noindex and are excluded from sitemap. Placeholder
  legal claims replaced with honest current static-site notices. Owner must
  supply full online-service terms before backend/payment launch.
- Local production build and TypeScript validation passed; export checker
  passed 30 indexable pages and 1090 local link/asset references. npm audit found
  zero vulnerabilities after Next 15.5.24 and scoped PostCSS/sharp overrides.
  Public DNS/HTTPS was subsequently validated on September 12 as recorded above.
- Pages custom domain configured; deployment workflow only publishes on explicit
  main/site-branch pushes, never PR events. Inspect the site PR and Pages run for
  exact commit/deployment result. Initial site branch allowed in github-pages
  environment; remove that allowance and workflow branch after merging.
- Backend PR #11 was merged into main as `3889632` during this task; its CI passed. VM is closed; user
  explicitly rejected changes to existing Proxmox services/443, which is occupied.
  Read `ops/private-vm-staging` handoff for VM evidence. Do not add port forwards.
- DNS setup from [website instructions](../web/README.md) and HTTPS validation
  are complete. Owner supplies the Search Console verification record before
  ownership verification/sitemap submission; backend integration is separate.
- User's unrelated ZIP exports, log and nested `website/` remain untouched and
  uncommitted. Credentials and local machine paths are not synchronized.

Historical records below describe earlier tasks.
## Previous task: closed VM stage (PR #11 merged)

- Historical branch `ops/private-vm-staging`, based on main `be9af16`, is merged
  through PR #11. Continue on the active website branch above.
- Deployed a closed Ubuntu 24.04 VM stage: Docker/Compose, separate API/worker,
  root-only generated credentials, loopback-only API, host UFW allowing SSH,
  project-scoped nftables egress policy and systemd startup ordering.
- Application image was built from `be9af16fa7b718f16028c7b746f7807d5c896d7d`:
  `sha256:15d062fa52b8d9bb3e3cdea83045e4481ae72eb7476be87087404ccaafd476b3`.
  Ops files are deployed separately from that immutable application image.
- Fixed worker Compose healthcheck: GET instead of wget spider/HEAD. The old
  probe falsely reported unhealthy although GET and authenticated API health
  succeeded. Both services are now healthy after stage service restart.
- VM checks passed: non-root/read-only/capability/resource limits, API loopback
  binding, worker unpublished, real remote-worker health, Secure/HttpOnly guest
  cookie, CSRF rejection, private-target rejection and untrusted Host rejection.
- Live network checks passed: metadata, bridge-host, NAT hairpin and arbitrary
  HTTPS denied with increasing nftables rejection counters; API direct IMAP
  denied; worker DNS and certificate-verified IMAP TLS reached two authorized
  servers. No mailbox login, migration job or message mutation in this stage.
- Python: all 36 tests passed in WSL with age, including six new staging tests.
  Native Windows Go could not run: incomplete temporary toolchain, missing
  standard-library `unsafe`. Do not describe that attempt as a test pass.
- Fallback verification passed on the VM in the pinned Go builder container:
  `go test -race ./...` and `go vet ./...`, with no network and bounded resources.
  Application Go sources are unchanged from the image baseline. Documentation
  checker passed (92 local link references); Python syntax compilation passed.
- No DNS/NAT, HTTPS, Proxmox settings, filesystem resize, full VM reboot,
  off-site backup or public deployment was performed. SSH authentication was
  not weakened or disabled. Temporary deployment sudo access remains; arrange
  its removal only after verifying a normal administrative fallback.
- Next two steps: (1) owner confirms staging DNS and NAT/reverse proxy, then
  configure HTTPS and a restricted pilot; (2) configure an owner-provided off-site
  backup destination, prove restore, then schedule VM reboot acceptance.
- See [private staging runbook](../deploy/staging/README.md). Server addresses,
  SSH keys and generated secrets are intentionally absent from the repository.

The sections below retain historical implementation evidence; their statements
about no VPS refer to the earlier tasks, not the current closed stage.

## Where to continue

- Repository: `Anton-Babaskin/MoveMailbox` (GitHub is canonical).
- Presentation task: `docs/repository-showcase`, based on main `162353a`, is
  complete. PR #10 passed CI run `34491518564` and was integrated into main as
  merge commit `1949d02ac83b4eae35e18d3dda7746e8780df102` on September 10.
  The branch remains as a historical remote ref; start new work from updated
  `main`, not from the presentation branch.
- This task adds a new English/Russian repository overview, original SVG banner
  and mail-flow diagram, setup/configuration guides, documentation index,
  contribution/support instructions, issue/PR templates and a changelog.
  GitHub description, website and topics were refreshed; private vulnerability
  reporting was verified enabled. No release tag or asset was replaced.
- Local verification: Go tests/vet, documentation links and all 30 Python tests
  passed in Linux/WSL with age installed, including four docs-checker tests.
  The full backup suite is not native-Windows compatible (POSIX directory fsync
  and symlinks); its initial Windows attempt failed and was rerun in WSL.
  Both SVGs were rasterized and visually inspected. Consult this
  task's exact PR SHA for full CI results; no production behavior was changed.
- The MoveMailbox license choice is still awaiting the owner. Do not select a
  license, label the project open source or reinterpret imapsync's license as
  permission for the whole repository. THIRD_PARTY_NOTICES.md is a scoped
  inventory, not a completed transitive/container redistribution audit.
- Integrated baseline: `main`, merge commit `c1b2c601fe128baa31505f4b6e247a5522081d3f`.
  [PR #9](https://github.com/Anton-Babaskin/MoveMailbox/pull/9) was merged on
  September 10 with the owner's authorization. Its development branch
  `feature/live-imap-storage-recovery` is retained for reference, not active work.
- Continue new implementation on a fresh feature branch from safely updated main.
  Fetch and inspect the current main CI; do not mistake pre-merge checks for a
  completed post-merge run.
- Published [v0.4.0-preview](https://github.com/Anton-Babaskin/MoveMailbox/releases/tag/v0.4.0-preview)
  still points to `b1eca4b2494712b1492ddcc165187b76056bb8c5`, now an ancestor of main.
  Its tag and five platform archives were not rewritten or promoted to stable.
  CI `34469906451` and release workflow `34470545536` passed for that exact SHA.
- Follow root `AGENTS.md` and [two-computer workflow](TWO-COMPUTERS.md). Fetch all
  branches first; do not reset another computer's local work or merge all refs.

## Completed in this task

1. Finished the previous stage's handoff: confirmed PR #8 merged and main CI
   green, then started this branch from the updated main.
2. Added portable Codex instructions, safe start/end Git synchronization rules
   and this progress record. No global settings or automatic background sync.
3. Extended the bounded ENOSPC harness with an explicitly authorized real-IMAP
   mode. The test wrapper pauses **after native imapsync success, before worker
   finalization**; it never modifies native arguments or production code.
4. Real copy + ENOSPC without restart passed: no false success; terminal failure
   persisted after capacity returned, attempts=1, credential envelope removed.
5. Real copy + ENOSPC + SIGKILL passed: same database retained by a holder,
   opted-in ordinary recovery completed in attempts=2 after lease expiry.
6. Both runs: SHA-256, flags, INTERNALDATE and message count matched; subsequent
   transfers copied zero messages; source unchanged, guest isolation and empty
   terminal envelopes verified, no mailbox passwords in service logs.
7. Added an operator-safe `age` metadata backup utility with atomic object commit,
   manifest/checksum validation, traversal/link/size limits and no-overwrite
   restore. It never includes worker private keys or mailbox contents.
8. Added 26 offline tests and a Docker backup drill. Demo encrypted backup,
   interrupted/corrupt/truncated object rejection, fresh-volume restore and a
   post-restore migration all pass. Rotation guard and coordinated key/token
   rotation pass in the Docker remote-worker drill.

Evidence, sanitized job IDs and reproduction: [PILOT.md](PILOT.md), September 10
section. All temporary lab containers were stopped. Test mail and ordinary lab
volumes were retained; the bounded worker tmpfs disappears after its last mount.
The test gate bind mount was temporary; recreate these labs with the harness,
do not just restart their stopped containers.

## Verification and honest limits

- Local Windows Go 1.27: `go test ./...` and `go vet ./...` passed.
- WSL Python: 26 offline harness tests passed, including age round-trip, archive
  commit, corruption, path-safety, rotation-gate and ENOSPC tests.
- Both new live-mail modes passed with native imapsync and verified IMAP TLS,
  guest API and encrypted remote-worker queue, not the demo engine.
- CI is authoritative for the exact pushed SHA: inspect the current branch PR
  checks for Linux race/vet/vulnerability tests, builds and Docker regression
  matrix. Do not infer a new head is green from the baseline run above.
- This is disk exhaustion at **post-copy finalization**, not ENOSPC injected
  during the APPEND literal. Exact APPEND disconnect/lost-ACK tests are separate
  previous proofs. Neither result establishes universal exactly-once delivery.
- Live strict mirror was not rerun here; destructive replay remains forbidden
  and is covered by the earlier demo crash matrix. No production policy changed.
- No VPS, production KMS, off-site provider or public launch is implied.
- The encrypted backup drill uses a local directory as an object-store model; it
  is not evidence of an actual S3/B2/Wasabi off-site upload or provider ACL.

## Next two proposed technical steps

1. Run the same backup/restore against a user-provided encrypted off-site bucket
   on the VPS, with object lock/versioning and independent checksum retrieval.
2. Add paid-account/magic-link entitlements and a production deployment gate
   only after VPS egress firewall, HTTPS, retention and incident contacts are
   configured. Keep free guest migration without registration.

MVP release gates still include deployment egress/SSRF enforcement, external
provider coverage, load/abuse tests, ownership of retention/alerts, HTTPS and
production secrets. See [ROADMAP.md](ROADMAP.md).

## Files deliberately not synchronized

This machine has unrelated site ZIP/tar exports, a local log, a Replit prompt
and an untracked nested `website/` repository. They were preserved, not staged
or deleted. Site-source synchronization needs its own explicit repository scope.
Mailbox credentials and generated service keys are never part of the handoff.
