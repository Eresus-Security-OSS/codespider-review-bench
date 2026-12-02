import { DomainEvent, EntityState, reconcile } from './reconcile';

/** Apply each batch atomically; a conflict leaves the prior snapshot untouched. */
export class EventStore {
  private states = new Map<string, EntityState>();

  get(entityId: string): EntityState | undefined {
    return this.states.get(entityId);
  }

  snapshot(): ReadonlyMap<string, EntityState> {
    return new Map(this.states);
  }

  apply(events: readonly DomainEvent[]): void {
    let staged: Map<string, EntityState> | undefined;
    for (const event of events) {
      const current = (staged ?? this.states).get(event.entityId);
      const next = reconcile(current, event);
      if (next !== current) {
        staged ??= new Map(this.states);
        staged.set(event.entityId, next);
      }
    }
    if (staged !== undefined) this.states = staged;
  }
}
