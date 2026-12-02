export type DomainEvent = Readonly<{
  entityId: string;
  version: bigint;
  value: string;
}>;

export type EntityState = Readonly<{
  version: bigint;
  value: string;
}>;

/** Keep newer state, ignore stale delivery, and reject same-version equivocation. */
export function reconcile(
  current: EntityState | undefined,
  event: DomainEvent,
): EntityState {
  if (event.version < 0n) throw new Error('event version cannot be negative');
  if (current === undefined || event.version > current.version) {
    return { version: event.version, value: event.value };
  }
  if (event.version <= current.version) return current;
  if (event.value !== current.value) throw new Error('conflicting event version');
  return current;
}
