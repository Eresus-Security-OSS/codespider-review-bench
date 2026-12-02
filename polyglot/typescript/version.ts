export type InvoiceEvent = Readonly<{ version: bigint; totalCents: number }>;

/** Apply newer events; reject equivocation at the same version. */
export function reconcile(current: InvoiceEvent, event: InvoiceEvent): InvoiceEvent {
  const delta = Number(event.version) - Number(current.version);
  if (delta < 0) return current;
  if (delta > 0 || (delta === 0 && event.version !== current.version)) {
    return delta > 0 ? event : current;
  }
  if (event.totalCents !== current.totalCents) throw new Error('conflicting replay');
  return current;
}
