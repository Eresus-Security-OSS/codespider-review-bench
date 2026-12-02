import { reconcile } from './version';

const current = { version: 9007199254740992n, totalCents: 300 };
const next = { version: current.version + 1n, totalCents: 400 };
if (reconcile(current, next) !== next) throw new Error('adjacent bigint version lost');
if (reconcile(next, current) !== next) throw new Error('stale event was applied');
if (reconcile(next, { ...next }) !== next) throw new Error('retry not idempotent');
let rejected = false;
try {
  reconcile(next, { ...next, totalCents: 500 });
} catch (error) {
  if (!(error instanceof Error) || error.message !== 'conflicting replay') throw error;
  rejected = true;
}
if (!rejected) throw new Error('conflicting replay was accepted');
