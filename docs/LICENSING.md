# Licensing status

## MoveMailbox

MoveMailbox is free to use, including at work, under the [MoveMailbox License](../LICENSE)
([Russian translation](LICENSE.ru.md)). It is not an open-source license: the copyright
holder keeps exclusive rights. In short:

- use it for free, also to move mail for paying clients;
- share released archives unchanged and free of charge;
- ask before selling it, sharing changed versions, rebranding it or offering it as a paid
  online service.

The license text decides, not this summary. Earlier previews were released without a
license file.

## imapsync

imapsync is a separate upstream project. Its official source identifies its
license as NOLIMIT Public License (NLPL) and states that there are no limits on
what may be done with the work and license. The program archives include the
unmodified imapsync 2.314 with its licence text:

- <https://imapsync.lamiral.info/LICENSE>
- <https://github.com/imapsync/imapsync/blob/master/LICENSE>

The fact that the upstream author sells official downloads and support does not
create a commercial-use ban in that license. The Docker image builds on
the upstream Docker image `gilleslamiral/imapsync:2.319`, pinned to digest
`sha256:161336e1a6db587bc42ea1126cfc9b6afa67ea92b408ea4c4454f7f771561aa4`.

Before each release that bundles or redistributes imapsync, re-check the exact
artifact's license and dependencies, retain upstream notices, and record the
reviewed imapsync version/digest in the release materials. This document is a
technical inventory, not legal advice.
