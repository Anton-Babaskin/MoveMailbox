import test from 'node:test';
import assert from 'node:assert/strict';
import { engineMode } from './engine-mode.mjs';

const health = (engine, execution, more) => ({ status: 'ok', engine, execution, available: true, ...more });

test('known programs are recognised and follow availability', () => {
  for (const [engine, execution, mode] of [
    ['imapsync', 'in-process', 'local'],
    ['imapsync-isolated-worker', 'embedded-worker', 'hosted'],
    ['imapsync-remote-worker', 'remote-worker', 'hosted'],
    ['demo', 'in-process', 'simulated'],
    ['demo-isolated-worker', 'embedded-worker', 'simulated'],
  ]) {
    assert.deepEqual(engineMode(health(engine, execution)), { mode, ready: true });
    assert.deepEqual(engineMode(health(engine, execution, { available: false })), { mode, ready: false });
  }
});

test('anything unknown, mixed or incomplete stays closed', () => {
  for (const value of [null, undefined, '', {}, [], health('unknown', 'in-process'), health('imapsync', 'remote-worker'),
    health('imapsync-remote-worker', 'in-process'), health('imapsync'), health(undefined, 'in-process'), health('toString', ''),
    health(['imapsync'], 'in-process'), health('imapsync', ['in-process']), health('imapsync', 'in-process', { status: ['ok'] }),
    health('imapsync', 'in-process', { status: 'starting' }), health('imapsync', 'in-process', { status: undefined }),
    health('imapsync', 'in-process', { available: 'true' }), health('imapsync', 'in-process', { available: undefined })]) {
    assert.deepEqual(engineMode(value), { mode: 'unknown', ready: false }, JSON.stringify(value));
  }
});
