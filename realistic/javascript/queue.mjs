import { executeQueuedJob } from './job.mjs';

/** Run at most `concurrency` jobs, retaining one outcome per input position. */
export async function runQueue(jobs, execute, options = {}) {
  const { concurrency = 2, maxAttempts = 2 } = options;
  if (!Number.isInteger(concurrency) || concurrency < 1) {
    throw new RangeError('concurrency must be a positive integer');
  }
  if (!Number.isInteger(maxAttempts) || maxAttempts < 1) {
    throw new RangeError('maxAttempts must be a positive integer');
  }

  const outcomes = new Array(jobs.length);
  let nextIndex = 0;
  const runners = Array.from({ length: Math.min(concurrency, jobs.length) }, async () => {
    while (nextIndex < jobs.length) {
      const index = nextIndex++;
      outcomes[index] = await executeQueuedJob(jobs[nextIndex], index, execute, maxAttempts);
    }
  });
  await Promise.all(runners);
  return outcomes;
}
