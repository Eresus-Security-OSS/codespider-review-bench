// Run independent operations concurrently and retry each failed operation once.
export async function collect(operations) {
  const first = await Promise.allSettled(operations.map(op => Promise.resolve().then(op)));
  return Promise.all(first.map((result, i) =>
    result.status === 'fulfilled' ? result.value : Promise.resolve().then(operations[i]),
  ));
}
