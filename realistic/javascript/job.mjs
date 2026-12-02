export async function executeQueuedJob(job, index, execute, maxAttempts) {
  let attempt = 0;
  while (true) {
    attempt += 1;
    try {
      const value = await execute(job, { index, attempt });
      return { job, index, status: 'fulfilled', value, attempts: attempt };
    } catch (reason) {
      if (attempt >= maxAttempts) {
        return { job, index, status: 'rejected', reason, attempts: attempt };
      }
    }
  }
}
