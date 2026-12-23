MoveMailbox — Linux / macOS preview

Unpack the archive and open a terminal in that directory.

REAL MIGRATION
1. Install imapsync 2.314 or newer; it is NOT bundled.
   macOS:  brew install imapsync        (Homebrew: https://brew.sh)
   Linux:  follow https://imapsync.lamiral.info/#install for your distribution
2. Run:    ./movemailbox
   For a program outside PATH: ./movemailbox --imapsync /full/path/to/imapsync

imapsync is checked before the browser opens. If it is missing, broken or too
old, MoveMailbox stops and explains what to do. It never simulates a transfer.

DEMO, no mail servers are contacted:
  ./movemailbox --demo

A running copy is reused only in the same mode; close a demo before real work.
Demo and real history are stored in separate files.

Do not expose the local UI to the Internet. Hosted API/worker deployment is a
separate topology documented in operations/. Backup operator scripts require
Python 3.11+ and age 1.3.2 on Linux/WSL.

These preview binaries are not signed/notarized. macOS may require approval in
Privacy & Security; only approve an archive you verified from the official repo.
Verify SHA256SUMS.txt and BUILD-INFO.txt before running. Report problems without
mailbox passwords, cookies or message content.
