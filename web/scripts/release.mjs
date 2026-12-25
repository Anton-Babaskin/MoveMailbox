import { createHash } from 'node:crypto';
import { archiveName, downloadUrl, platforms, repository } from '../data/platforms.mjs';

// Do not put a token on public asset requests, including redirects to the CDN.
// The API call may use one: CI machines share an anonymous limit of GitHub.
export async function publishedRelease(request = fetch, token = process.env.GITHUB_TOKEN) {
  const api = await request(`https://api.github.com/repos/${repository}/releases/latest`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    signal: AbortSignal.timeout(20_000),
  });
  if (api.status === 404) throw new Error('No public stable MoveMailbox release. Publish the verified archives first.');
  if (api.status !== 200) throw new Error(`GitHub Releases: HTTP ${api.status}`);
  const { tag_name: tag, draft, prerelease, assets } = await api.json();
  if (draft !== false || prerelease !== false || typeof tag !== 'string' || !/^v\d+\.\d+\.\d+$/.test(tag)) {
    throw new Error('Expected a published stable vX.Y.Z release');
  }

  function asset(name) {
    const matches = assets.filter(a => a.name === name);
    const a = matches[0];
    if (matches.length !== 1 || a.state !== 'uploaded' || a.browser_download_url !== downloadUrl(tag, name)
        || !Number.isSafeInteger(a.size) || a.size <= 0) {
      throw new Error(`Missing or invalid release asset: ${name}`);
    }
    return a;
  }
  const archives = platforms.map(p => [p.key, asset(archiveName(tag, p))]);
  const sums = asset('SHA256SUMS.txt');
  const manifest = await request(sums.browser_download_url, { signal: AbortSignal.timeout(20_000) });
  if (manifest.status !== 200) throw new Error(`SHA256SUMS.txt: HTTP ${manifest.status}`);
  const lines = (await manifest.text()).trimEnd().split(/\r?\n/);
  if (lines.length !== archives.length) throw new Error('Expected exactly five checksums');

  const files = {};
  for (const [key, a] of archives) {
    const response = await request(a.browser_download_url, { signal: AbortSignal.timeout(90_000) });
    if (response.status !== 200 || !response.body) throw new Error(`${a.name}: HTTP ${response.status}`);
    const hash = createHash('sha256');
    let bytes = 0;
    for await (const chunk of response.body) {
      bytes += chunk.length;
      if (bytes > a.size) throw new Error(`Oversized download: ${a.name}`);
      hash.update(chunk);
    }
    const sha256 = hash.digest('hex');
    if (bytes !== a.size || !lines.includes(`${sha256}  ${a.name}`) || (a.digest && a.digest !== `sha256:${sha256}`)) {
      throw new Error(`Size or SHA-256 mismatch: ${a.name}`);
    }
    files[key] = { bytes, sha256 };
  }
  return { tag, files };
}
