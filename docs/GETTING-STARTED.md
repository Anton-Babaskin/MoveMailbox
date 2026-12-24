# Getting started

### Program for Windows, macOS and Linux

1. Download the archive for your system from [Releases](https://github.com/Anton-Babaskin/MoveMailbox/releases)
   and unpack it completely. Keep the `engine` folder next to the program.
2. Start `movemailbox.exe`, `MoveMailbox.app` or `movemailbox`. Its page opens in the
   browser. Windows and macOS ask once whether to open an unsigned program;
   `README.txt` in the archive shows the steps.
3. Enter both mailboxes, check the connections and start the transfer.

The program has no window. Closing the browser tab does not stop a transfer: start the
program again and its page shows the running or the latest one. **Quit the program** on
the page closes it and asks first if a transfer is running.

imapsync is included and is checked before the page opens. If it cannot start, the
program says why in a system dialog and stops. If port `8080` is used by another
program, a free local port is chosen. One history file belongs to one running copy.

History: `movemailbox.db` in `%AppData%\MoveMailbox` (Windows),
`~/Library/Application Support/MoveMailbox` (macOS) or `~/.config/MoveMailbox` (Linux).
It contains mailbox identifiers, status, counters and bounded logs, never IMAP
passwords. Use `--database` to select another location. The log `movemailbox.log` is next
to `movemailbox.exe` on Windows, and next to the history file on other systems when the
program is started without a terminal.

### From source

The module requires Go 1.26 or newer and declares a reproducible Go toolchain in
`go.mod`. Build the interface once with Node 24, and the engine once with a C compiler
and make (Windows downloads the author's program instead):

```bash
cd web
npm ci --ignore-scripts
npm run export
cd ..
scripts/build-engine.sh engine
go run ./cmd/mailbox-migrator --imapsync "$PWD/engine/imapsync" --open
```

Without `--imapsync` the program looks for `engine/` next to itself, then for
`imapsync` 2.314 or newer in `PATH`. Re-export after interface changes.

Recovery drills need transfers without mail servers. Only a build with
`-tags simulation` accepts `--demo`; the released program and image refuse it.

### Docker

```bash
docker compose up --build
```

Compose publishes MoveMailbox only on `127.0.0.1:8080`. The service runs with a
read-only root filesystem, drops Linux capabilities, uses memory-backed working
directories, persists credential-free history in the `movemailbox-data` volume,
and applies configurable CPU, memory, and process limits.

The upstream imapsync image is currently built for `linux/amd64`, so the Compose
service declares that platform explicitly.

For the separated hosted topology, generate a recipient key pair and internal
token once, copy the output into a private environment file, and add the public
gateway settings:

```bash
umask 077
./movemailbox keygen > .env.hosted
chmod 600 .env.hosted
# Add MOVEMAILBOX_PUBLIC_MODE=true, MOVEMAILBOX_SESSION_SECRET and
# MOVEMAILBOX_ALLOWED_HOSTS=movemailbox.com to .env.hosted.
docker compose --env-file .env.hosted --profile hosted up --build
```

Never commit `.env.hosted`. The API container receives only the X25519 public
key and the internal authentication token. The private recipient key and
encrypted job queue live only in `movemailbox-worker`, on a separate volume.
The worker continues accepted jobs across API restarts and applies bounded
retries after an interrupted worker run. Destructive strict-mirror jobs never
automatically retry after failure or interruption. This topology is a security boundary,
but not by itself a public-launch approval: trusted HTTPS, egress filtering,
operational monitoring and the remaining roadmap gates are still required.

See the [worker deployment and recovery guide](WORKER.md) for key isolation,
transport security, native-process limitations and the reproducible crash drill.
Keep `.env.hosted` as a Compose interpolation file: **do not source it into the
API process**, which deliberately refuses to start with a worker private key.


## Advanced migration modes

Dry run maps to `--dry`; credentials only to `--justlogin`; sizes only to
`--justfoldersizes`; folder creation only to `--justfolders`.
Choose at most one of credentials, sizes or folder creation. These can be combined
with dry run, but not strict mirror. Dry run alone can preview a confirmed mirror.
The legacy API field `justVerbose` aliases `dryRun`, not a separate engine option.

Strict mirror is destructive: test on disposable mailboxes and back up the
destination. UI confirmation does not replace checking the chosen destination,
folder selection and subfolder before every destructive run.

[Configuration](CONFIGURATION.md) · [Documentation](README.md)
