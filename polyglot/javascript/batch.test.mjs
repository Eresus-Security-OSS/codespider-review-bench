import assert from 'node:assert/strict';
import test from 'node:test';
import { collect } from './batch.mjs';

test('a synchronous transient failure retries only the failed operation', async () => {
  const calls = [0, 0, 0];
  const actual = await collect([
    async () => { calls[0]++; return 'first'; },
    () => { if (++calls[1] === 1) throw new Error('transient'); return 'second'; },
    async () => { calls[2]++; return 'third'; },
  ]);
  assert.deepEqual(actual, ['first', 'second', 'third']);
  assert.deepEqual(calls, [1, 2, 1]);
});

test('a permanent failure is returned after exactly two attempts', async () => {
  let attempts = 0;
  await assert.rejects(collect([() => { attempts++; throw new Error('terminal'); }]), /terminal/);
  assert.equal(attempts, 2);
});
