import test from 'node:test';
import assert from 'node:assert/strict';
import { bindMirrorReset, createMirrorConsent } from './mirror-safety.mjs';

test('provider, security and port changes invalidate destructive consent', () => {
  const controls = Array.from({length: 3}, () => new EventTarget());
  let armed = true;
  bindMirrorReset(controls, () => { armed = false; });
  for (const control of controls) {
    armed = true;
    control.dispatchEvent(new Event('change'));
    assert.equal(armed, false);
  }
});

test('typed endpoint changes invalidate consent and cleanup detaches listeners', () => {
  const control = new EventTarget();
  let resets = 0;
  const cleanup = bindMirrorReset([control], () => { resets++; });
  control.dispatchEvent(new Event('input'));
  assert.equal(resets, 1);
  cleanup();
  control.dispatchEvent(new Event('change'));
  control.dispatchEvent(new Event('input'));
  assert.equal(resets, 1);
});

const plan = () => ({
  source: { host: 'a.example', port: 993, security: 'tls', username: 'a', password: 'one' },
  destination: { host: 'b.example', port: 993, security: 'tls', username: 'b', password: 'two' },
  options: { folders: ['INBOX', 'Sent'], destinationSubfolder: 'Old', dryRun: false },
});

test('one confirmation permits exactly one run of the confirmed plan', () => {
  const consent = createMirrorConsent();
  assert.equal(consent.spend(plan()), false);
  consent.grant(plan());
  assert.equal(consent.spend(plan()), true);
  assert.equal(consent.spend(plan()), false);
  consent.grant(plan());
  consent.revoke();
  assert.equal(consent.spend(plan()), false);
});

test('any change of what would be deleted invalidates the confirmation', () => {
  const changes = {
    'source host': p => { p.source.host = 'c.example'; },
    'destination host': p => { p.destination.host = 'c.example'; },
    'destination login': p => { p.destination.username = 'c'; },
    'port': p => { p.destination.port = 143; },
    'security': p => { p.source.security = 'starttls'; },
    'swapped sides': p => { [p.source, p.destination] = [p.destination, p.source]; },
    'fewer folders': p => { p.options.folders = ['INBOX']; },
    'more folders': p => { p.options.folders.push('Drafts'); },
    'all folders': p => { delete p.options.folders; },
    'subfolder': p => { p.options.destinationSubfolder = ''; },
    'dry run': p => { p.options.dryRun = true; },
    'folders only': p => { p.options.justFolders = true; },
  };
  for (const [name, change] of Object.entries(changes)) {
    const consent = createMirrorConsent();
    consent.grant(plan());
    const changed = plan();
    change(changed);
    assert.equal(consent.spend(changed), false, name);
    assert.equal(consent.spend(plan()), false, `${name}: a mismatch must also spend the confirmation`);
  }
  const consent = createMirrorConsent();
  consent.grant(plan());
  const reordered = plan();
  reordered.options.folders.reverse();
  assert.equal(consent.spend(reordered), true, 'order of the same folders is irrelevant');
});
