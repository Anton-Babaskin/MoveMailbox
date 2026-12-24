// Confirmation belongs to the current endpoints, including provider/security/port selects.
export function bindMirrorReset(controls, reset) {
  for (const control of controls) {
    control.addEventListener('input', reset);
    control.addEventListener('change', reset);
  }
  return () => {
    for (const control of controls) {
      control.removeEventListener('input', reset);
      control.removeEventListener('change', reset);
    }
  };
}

// Everything that decides what a strict mirror deletes. Passwords are left out:
// they do not change the target and must not be kept in one more place.
export function mirrorPlanKey({ source, destination, options }) {
  const side = ({ host, port, security, username }) => [host.toLowerCase(), port, security, username];
  return JSON.stringify([
    side(source), side(destination),
    options.folders ? [...options.folders].sort() : null,
    options.destinationSubfolder || '',
    !!options.dryRun, !!options.justLogin, !!options.justFolderSizes, !!options.justFolders,
  ]);
}

// One confirmation allows one run of exactly the confirmed plan.
export function createMirrorConsent() {
  let confirmed = null;
  return {
    grant(plan) { confirmed = mirrorPlanKey(plan); },
    revoke() { confirmed = null; },
    // Always spends the confirmation, whether or not the plan still matches.
    spend(plan) {
      const valid = confirmed !== null && confirmed === mirrorPlanKey(plan);
      confirmed = null;
      return valid;
    },
  };
}
