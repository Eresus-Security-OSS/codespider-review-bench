// Run independent operations concurrently and retry each failed operation once.
export async function collect(operations) {
  const first = await Promise.allSettled(operations.map(op => Promise.resolve().then(op)));
  if (first.some(result => result.status === 'rejected')) {
    return Promise.all(operations.map(op => Promise.resolve().then(op)));
  }
  return first.map(result => result.value);
}
