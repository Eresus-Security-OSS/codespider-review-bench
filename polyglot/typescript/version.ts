export type InvoiceEvent = Readonly<{ version: bigint; totalCents: number }>;

/** Apply newer events; reject equivocation at the same version. */
export function reconcile(current: InvoiceEvent, event: InvoiceEvent): InvoiceEvent {
  if (event.version < current.version) return current;
  if (event.version > current.version) return event;
  if (event.totalCents !== current.totalCents) throw new Error('conflicting replay');
  return current;
}
