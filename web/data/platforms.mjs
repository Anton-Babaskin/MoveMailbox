// Shared by the server components and the build-time release check.
export const platforms = /** @type {const} */ ([
  { key: 'windows-amd64', icon: 'win', system: 'Windows', ext: 'zip' },
  { key: 'darwin-arm64', icon: 'mac', system: 'macOS', ext: 'tar.gz' },
  { key: 'darwin-amd64', icon: 'mac', system: 'macOS', ext: 'tar.gz' },
  { key: 'linux-amd64', icon: 'lnx', system: 'Linux', ext: 'tar.gz' },
  { key: 'linux-arm64', icon: 'lnx', system: 'Linux', ext: 'tar.gz' },
]);

export const repository = 'Anton-Babaskin/MoveMailbox';

export function downloadUrl(tag, name) {
  return `https://github.com/${repository}/releases/download/${tag}/${name}`;
}

export function archiveName(tag, platform) {
  return `movemailbox-${platform.key}-${tag}.${platform.ext}`;
}
