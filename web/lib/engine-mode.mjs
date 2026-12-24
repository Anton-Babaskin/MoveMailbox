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
  const mode = health && health.status === 'ok' && typeof health.available === 'boolean'
    && Object.hasOwn(KNOWN, `${health.engine}/${health.execution}`)
    ? KNOWN[`${health.engine}/${health.execution}`] : 'unknown';
  return { mode, ready: mode !== 'unknown' && health.available };
}
