import { EventStore } from './event_store';
import { DomainEvent, EntityState } from './reconcile';

function assert(condition: unknown, message: string): asserts condition {
  if (!condition) throw new Error(message);
}

function expectError(action: () => void, message: string): void {
  try {
    action();
  } catch (error) {
    assert(error instanceof Error && error.message === message, 'unexpected error');
    return;
  }
  throw new Error(`expected error: ${message}`);
}

const store = new EventStore();
const base: DomainEvent = {
  entityId: 'shipment-17',
  version: 9007199254740993n,
  value: 'packed',
};
const advanced: DomainEvent = { ...base, version: base.version + 1n, value: 'dispatched' };
store.apply([base, advanced]);
const dispatched = store.get(base.entityId);
assert(dispatched?.version === advanced.version, 'larger bigint version was lost');
assert(dispatched.value === 'dispatched', 'newer event value was lost');

store.apply([base, { ...advanced }]);
assert(store.get(base.entityId) === dispatched, 'stale or duplicate delivery changed state');
expectError(
  () => store.apply([{ ...advanced, value: 'returned' }]),
  'conflicting event version',
);
assert(store.get(base.entityId) === dispatched, 'conflicting replay mutated state');

const beforeBatch = store.get(base.entityId);
expectError(
  () => store.apply([
    { entityId: 'shipment-17', version: advanced.version + 1n, value: 'loaded' },
    { entityId: 'shipment-18', version: 1n, value: 'created' },
    { entityId: 'shipment-17', version: advanced.version + 1n, value: 'misrouted' },
  ]),
  'conflicting event version',
);
assert(store.get(base.entityId) === beforeBatch, 'failed batch leaked a staged update');
assert(store.get('shipment-18') === undefined, 'failed batch committed a later entity');

const snapshot = store.snapshot();
(snapshot as Map<string, EntityState>).clear();
assert(store.get(base.entityId) === dispatched, 'snapshot exposed the live state map');
