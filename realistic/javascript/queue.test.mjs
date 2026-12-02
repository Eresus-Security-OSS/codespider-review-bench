import assert from 'node:assert/strict';
import test from 'node:test';
import { runQueue } from './queue.mjs';

function deferred() {
  let resolve;
  const promise = new Promise((done) => { resolve = done; });
  return { promise, resolve };
}

test('concurrent retries preserve input association and skip completed work', { timeout: 2000 }, async () => {
  const jobs = ['slow-export', 'retry-index', 'quick-export'];
  const slowGate = deferred();
  const otherJobsDone = deferred();
  const calls = new Map(jobs.map((job) => [job, 0]));
  const completionOrder = [];
  let otherSuccesses = 0;
  let active = 0;
  let peakActive = 0;

  const running = runQueue(jobs, async (job, { attempt }) => {
    active += 1;
    peakActive = Math.max(peakActive, active);
    try {
      calls.set(job, calls.get(job) + 1);
      if (job === 'slow-export') await slowGate.promise;
      if (job === 'retry-index' && attempt === 1) throw new Error('temporary');
      completionOrder.push(job);
      if (job !== 'slow-export' && ++otherSuccesses === 2) otherJobsDone.resolve();
      return `${job}:done`;
    } finally {
      active -= 1;
    }
  }, { concurrency: 3, maxAttempts: 2 });

  await otherJobsDone.promise;
  slowGate.resolve();
  const outcomes = await running;

  assert.deepEqual(outcomes.map(({ job }) => job), jobs);
  assert.deepEqual(outcomes.map(({ index }) => index), [0, 1, 2]);
  assert.deepEqual(outcomes.map(({ value }) => value), jobs.map((job) => `${job}:done`));
  assert.deepEqual([...calls.values()], [1, 2, 1]);
  assert.deepEqual([...completionOrder].sort(), [...jobs].sort());
  assert.equal(completionOrder[2], 'slow-export');
  assert.ok(peakActive >= 2 && peakActive <= 3);
});

test('permanent failure is returned after the configured attempts', async () => {
  const failure = new Error('destination unavailable');
  let attempts = 0;
  const [outcome] = await runQueue(['archive'], () => {
    attempts += 1;
    throw failure;
  }, { maxAttempts: 3 });

  assert.equal(outcome.status, 'rejected');
  assert.equal(outcome.reason, failure);
  assert.equal(outcome.attempts, 3);
  assert.equal(attempts, 3);
});

test('empty queue returns without invoking the executor', async () => {
  const outcomes = await runQueue([], () => {
    assert.fail('executor should not run for an empty queue');
  });
  assert.deepEqual(outcomes, []);
});
