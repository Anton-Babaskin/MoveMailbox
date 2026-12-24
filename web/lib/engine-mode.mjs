// Which program answered /api/health. Only exact, known combinations may open
// the password fields; anything new or incomplete keeps them closed.
const KNOWN = {
  'imapsync/in-process': 'local',
  'imapsync-isolated-worker/embedded-worker': 'hosted',
  'imapsync-remote-worker/remote-worker': 'hosted',
  'demo/in-process': 'simulated',
  'demo-isolated-worker/embedded-worker': 'simulated',
};

export function engineMode(health) {
  const { status, engine, execution, available } = health || {};
  // Strings only: an array such as ["imapsync"] would turn into a known name.
  const complete = status === 'ok' && typeof engine === 'string' && typeof execution === 'string'
    && typeof available === 'boolean';
  const name = complete ? `${engine}/${execution}` : '';
  const mode = Object.hasOwn(KNOWN, name) ? KNOWN[name] : 'unknown';
  return { mode, ready: mode !== 'unknown' && available };
}
