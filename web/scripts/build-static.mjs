// No POSIX-only VAR=value syntax: the same public build works on Windows/CI.
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

import { publishedRelease } from './release.mjs';

const release = await publishedRelease();
console.log(`Verified ${release.tag}: ${Object.keys(release.files).length} downloads`);
const root = fileURLToPath(new URL('../', import.meta.url));
for (const args of [
  [fileURLToPath(new URL('../node_modules/next/dist/bin/next', import.meta.url)), 'build', '--webpack'],
  [fileURLToPath(new URL('./add-csp.mjs', import.meta.url))],
]) {
  const result = spawnSync(process.execPath, args, {
    cwd: root, stdio: 'inherit',
    env: { ...process.env, MOVEMAILBOX_DOWNLOADS: JSON.stringify(release), NEXT_PUBLIC_STATIC_SITE: '1', NEXT_TELEMETRY_DISABLED: '1' },
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}
