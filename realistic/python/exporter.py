from dataclasses import dataclass
from typing import Protocol, Sequence

from checkpoint import FileCheckpoint


@dataclass(frozen=True)
class Event:
    sequence: int
    body: str


class EventSource(Protocol):
    def read_after(self, sequence: int, limit: int) -> list[Event]: ...


class EventSink(Protocol):
    def publish(self, events: Sequence[Event]) -> int:
        """Return the accepted prefix length; exceptions leave the batch replayable."""
        ...


@dataclass(frozen=True)
class ExportResult:
    cursor: int
    exported: int
    batches: int
    complete: bool


def export_events(
    source: EventSource,
    sink: EventSink,
    checkpoint: FileCheckpoint,
    batch_size: int,
) -> ExportResult:
    if batch_size <= 0:
        raise ValueError("batch_size must be positive")

    cursor = checkpoint.load()
    exported = 0
    batches = 0
    while True:
        batch = source.read_after(cursor, batch_size)
        if not batch:
            return ExportResult(cursor, exported, batches, True)

        previous = cursor
        for event in batch:
            if event.sequence <= previous:
                raise ValueError("source events must have increasing sequences")
            previous = event.sequence

        accepted = sink.publish(batch)
        if type(accepted) is not int or not 0 <= accepted <= len(batch):
            raise ValueError("sink acknowledgement must be a batch prefix length")
        batches += 1
        if accepted == 0:
            return ExportResult(cursor, exported, batches, False)

        cursor = batch[accepted - 1].sequence
        checkpoint.save(cursor)
        exported += accepted
        if accepted < len(batch):
            return ExportResult(cursor, exported, batches, False)
