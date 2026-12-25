import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import test from 'node:test';
import { publishedRelease } from './release.mjs';

const api = 'https://api.github.com/repos/Anton-Babaskin/MoveMailbox/releases/latest';
const base = 'https://github.com/Anton-Babaskin/MoveMailbox/releases/download/v1.2.3/';
const targets = ['windows-amd64', 'darwin-arm64', 'darwin-amd64', 'linux-amd64', 'linux-arm64'];
const sha = text => createHash('sha256').update(text).digest('hex');

function fixture() {
  const assets = [];
  const bodies = new Map();
  const release = { tag_name: 'v1.2.3', draft: false, prerelease: false, assets };
  function add(name, body) {
    const url = base + name;
    bodies.set(url, body);
    assets.push({ name, browser_download_url: url, state: 'uploaded', size: body.length, digest: `sha256:${sha(body)}` });
  }
  for (const key of targets) add(`movemailbox-${key}-v1.2.3.${key.startsWith('windows') ? 'zip' : 'tar.gz'}`, key);
  add('SHA256SUMS.txt', assets.map(a => `${a.digest.slice(7)}  ${a.name}\n`).reverse().join(''));
  function request(url) {
    if (url === api) return Response.json(release);
    return bodies.has(url) ? new Response(bodies.get(url)) : new Response(null, { status: 404 });
  }
  return { request, release, assets, bodies, first: assets[0].browser_download_url };
}

test('match five public downloads by name, not by order', async () => {
  const result = await publishedRelease(fixture().request);
  assert.equal(result.tag, 'v1.2.3');
  assert.deepEqual(result.files, Object.fromEntries(targets.map(k => [k, { bytes: k.length, sha256: sha(k) }])));
});

for (const [name, change, expected] of [
  ['draft', f => f.release.draft = true, /stable/],
  ['prerelease', f => f.release.prerelease = true, /stable/],
  ['RC tag', f => f.release.tag_name += '-rc.1', /stable/],
  ['missing archive', f => f.assets.shift(), /invalid release asset/],
  ['duplicate', f => f.assets.push(f.assets[0]), /invalid release asset/],
  ['missing checksums', f => f.assets.pop(), /invalid release asset/],
  ['different source', f => f.assets[0].browser_download_url = 'https://example.org/', /invalid release asset/],
  ['not uploaded', f => f.assets[0].state = 'starter', /invalid release asset/],
  ['unreachable archive', f => f.bodies.delete(f.first), /HTTP 404/],
  ['short body', f => f.bodies.set(f.first, 'x'), /mismatch/],
  ['long body', f => f.bodies.set(f.first, 'x'.repeat(25)), /Oversized/],
  ['wrong bytes', f => f.bodies.set(f.first, 'x'.repeat(targets[0].length)), /mismatch/],
  ['wrong API digest', f => f.assets[0].digest = `sha256:${sha('other')}`, /mismatch/],
  ['wrong checksum', f => {
    const key = base + 'SHA256SUMS.txt';
    f.bodies.set(key, f.bodies.get(key).replace(sha(targets[0]), sha('other')));
  }, /mismatch/],
]) {
  test(`reject ${name}`, async () => {
    const f = fixture();
    change(f);
    await assert.rejects(publishedRelease(f.request), expected);
  });
}

test('send the token to the API only', async () => {
  const f = fixture(), sent = [];
  await publishedRelease((url, options) => {
    sent.push([url, options.headers?.Authorization]);
    return f.request(url);
  }, 'secret');
  assert.deepEqual(sent.filter(([, value]) => value), [[api, 'Bearer secret']]);
  assert.equal(sent.length, 7);
});

test('no stable release is not a fallback to a prerelease', async () => {
  await assert.rejects(publishedRelease(() => new Response(null, { status: 404 })), /No public stable/);
});
