# MoveMailbox: shared project instructions

## Product and scope

- GitHub `Anton-Babaskin/MoveMailbox` is the canonical code/handoff repository.
  The owner works on two computers. Treat this file as portable project memory,
  not as a promise to synchronize chat history, secrets or local runtimes.
- Prioritize the utility/backend MVP, reliable migrations and security. Free
  hosted transfers are guest-first; accounts belong to paid services. Keep the
  public website's promises consistent with implemented backend behavior.
- Team and roles (owner instruction, 2026-12-22; supersedes the 2026-09-12
  Claude/Codex split). Work runs as an OpenClaw team:
  - **Developer — Claude (OpenClaw agent `developer`)** owns all implementation:
    migration utility, backend/API, workers, tests, website, frontend, design,
    content and SEO. Plans changes per file, implements them and opens PRs.
    Earlier Codex-written code is not sacrosanct: the developer may review and
    rewrite it when that improves correctness, clarity or maintainability, in
    scoped PRs that preserve behavior covered by tests unless a change is intended.
  - **Reviewer — OpenAI GPT (OpenClaw agent `reviewer`)** independently reviews
    every developer PR: runs tests/linters, hunts edge cases, typing, security and
    algorithmic bugs, and writes a concrete, critical review. The reviewer does not
    push to the developer's branch; findings go back to the developer.
  - **Owner** sets tasks and is the only one who merges PRs into `main`.
    `main` is protected: changes land only through pull requests.
  - Decisions (owner instruction, 2026-12-22): the developer settles minor,
    reversible technical choices without asking and reports them in the PR. Ask the
    owner about major ones: product behavior, security tradeoffs, cost, data loss,
    production and anything hard to undo.
  - Older documents (`docs/HANDOFF.md` and others) describe the previous split;
    treat those ownership notes as history, not current instructions.
- Read `docs/HANDOFF.md`, `docs/ROADMAP.md` and relevant test/runbook documentation
  before continuing work. Reply to the owner in Russian.

## Collaboration and mentoring (owner instruction, 2026-09-14)

- Act as the owner's development mentor and architecture partner. Explain in
  Russian, in plain language suited to a systems administrator: what changes,
  why it matters, how it is verified, and the operational tradeoff. Introduce
  terminology briefly in context, without turning every update into a lecture.
- Keep an outcome-driven sequence toward MVP. At each handoff distinguish
  implemented, tested, deployed and still pending; propose the next two concrete
  stages and explain their purpose.
- When a user choice is needed, explain the concrete alternatives and give a
  recommendation with the operational tradeoff (owner instruction, 2026-09-14).
- Choose tests by risk and new evidence. Keep checks for mail integrity, secrets,
  ownership, recovery, quota/concurrency and relevant load behavior. Do not add
  redundant tests or rerun unchanged suites without a reason; preserve required
  CI gates. Existing important tests must not be deleted merely to go faster.
- Load tests must have explicit limits (duration, requests/concurrency, CPU/RAM),
  measure errors/latency and recovery, and distinguish API capacity from actual
  IMAP throughput. Use isolated local/closed-stage fixtures; never load-test
  external mail providers or other infrastructure without specific authorization.

## Start of an implementation task: synchronize safely

1. Resolve the repository root, inspect `git status --short`, current branch,
   upstream, remotes and local-only commits. Verify the origin repository above.
2. Run `git fetch --all --prune --tags`. Check origin's fetch refspec; it should
   fetch all branch refs. Fetching all branches does NOT mean merging branches
   together or overwriting their local counterparts. Do not force-update tags.
3. Read the fetched handoff and inspect the active PR/branch status. If the last
   PR was merged, update local main with `--ff-only` and start a new feature
   branch from it. Otherwise continue the handoff branch, tracking its origin
   branch when first checking it out on another computer.
4. Fast-forward the chosen branch only when safe. Preserve all unrelated edits,
   untracked artifacts and local-only commits. If histories diverge, a merge
   would overlap dirty files, or the intended branch is ambiguous, explain the
   exact conflict and request direction. Never silently stash, reset, force-push,
   delete branches, discard files or merge every remote branch into main.
5. Re-read instructions/handoff on the selected branch after synchronization.
   Authentication/network failures are blockers to synchronization, not grounds
   to claim the other computer's changes have been received.

## End of an implementation task: leave a usable handoff

- The owner authorizes scoped commits and pushes of work requested in this
  project. Informational/review-only requests do not authorize unrelated writes.
- Run relevant checks, inspect the complete staged diff and check for secrets.
  Stage explicit paths, never indiscriminately `git add .`. Do not commit mailbox
  passwords, keys, real message content, databases/WAL, logs, runtime directories,
  generated archives or an unrelated nested repository such as `website/`.
- Update `docs/HANDOFF.md`: completed work, actual test evidence and limitations,
  active branch/PR, blockers, and the next two concrete steps. Do not store
  credentials, machine-specific paths or unverified success claims there.
- Commit the task changes, fetch once more, then push only the intended branch
  without force. If another computer advanced it, inspect the divergence first.
  Verify that the remote branch SHA matches local HEAD. Open/update the task PR.
- Agents never merge a PR, whatever the request says: only the owner merges into
  `main`. Publishing a release or deploying production requires a separate explicit
  authorization from the owner for that action.
- Report CI for the exact pushed SHA; distinguish local checks from CI and
  queued/running checks from success. If pushing is blocked, report local SHA,
  unpushed work and the action needed. Do not claim synchronization succeeded.
- Final response: what changed; checks/results; branch/commit/PR and sync status;
  remaining limitations; next two steps for approval. Preserve unrelated local
  artifacts and explicitly note that they were not synchronized.

## Technical safety and verification

- Keep IMAP TLS verification, public-target/SSRF checks, guest ownership, CSRF,
  quotas and encrypted credential envelopes enabled. Test-only fault hooks belong
  in isolated harnesses, not production bypasses.
- Never automatically replay destructive strict mirror. Never promise universal
  exactly-once behavior based on one provider fixture.
- Real mailbox tests require explicit authorization and disposable accounts.
  Read secrets from the test environment/secret mechanism; never print them or
  put them in GitHub. Do not reuse credentials from public documentation.
- Run `go test ./...`, `go vet ./...`, formatting checks, Python harness tests
  and relevant Docker drills. Linux CI runs `go test -race ./...` and dependency
  scanning; consult `.github/workflows/ci.yml` for pinned tool versions.
- Do not interpret missing WSL/Docker/tools as successful testing. Avoid filling
  the host disk: ENOSPC drills use an explicitly validated bounded test tmpfs.
