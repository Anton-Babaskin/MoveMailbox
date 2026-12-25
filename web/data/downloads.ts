import { platforms } from './platforms.mjs';

type PlatformKey = (typeof platforms)[number]['key'];
type Release = {
  tag: string;
  files: Record<PlatformKey, { bytes: number; sha256: string }>;
};

// Only build-static.mjs supplies this snapshot. The desktop export is offline:
// its own release cannot exist yet when the binaries are being packaged.
export function getRelease(): Release | null {
  if (process.env.NEXT_PUBLIC_STATIC_SITE !== '1') return null;
  const json = process.env.MOVEMAILBOX_DOWNLOADS;
  if (!json) throw new Error('Missing verified downloads. Run npm run build:static.');
  return JSON.parse(json);
}
