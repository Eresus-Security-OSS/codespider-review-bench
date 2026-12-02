import tempfile
import unittest
from pathlib import Path

from checkpoint import FileCheckpoint
from exporter import Event, ExportResult, export_events


class Source:
    def __init__(self, events):
        self.events = events
        self.reads = []

    def read_after(self, sequence, limit):
        self.reads.append((sequence, limit))
        return [event for event in self.events if event.sequence > sequence][:limit]


class PrefixSink:
    def __init__(self, acknowledgements):
        self.acknowledgements = iter(acknowledgements)
        self.calls = []
        self.delivered = []

    def publish(self, events):
        self.calls.append([event.sequence for event in events])
        accepted = next(self.acknowledgements)
        self.delivered.extend(events[:accepted])
        return accepted


class FailingSink:
    def publish(self, events):
        raise OSError("temporary destination failure")


class ExporterTest(unittest.TestCase):
    def test_partial_ack_advances_only_prefix_then_resume_sends_suffix(self):
        with tempfile.TemporaryDirectory() as directory:
            checkpoint = FileCheckpoint(Path(directory) / "cursor.json")
            events = [Event(i, f"event-{i}") for i in range(1, 5)]
            source = Source(events)
            sink = PrefixSink([2, 2])

            first = export_events(source, sink, checkpoint, batch_size=3)
            self.assertEqual(first, ExportResult(2, 2, 1, False))
            self.assertEqual(checkpoint.load(), 2)

            resumed = export_events(source, sink, checkpoint, batch_size=3)
            self.assertEqual(resumed, ExportResult(4, 2, 1, True))
            self.assertEqual(sink.calls, [[1, 2, 3], [3, 4]])
            self.assertEqual([event.sequence for event in sink.delivered], [1, 2, 3, 4])

    def test_empty_source_does_not_publish_or_create_checkpoint(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "cursor.json"
            checkpoint = FileCheckpoint(path)
            sink = PrefixSink([])

            result = export_events(Source([]), sink, checkpoint, batch_size=5)

            self.assertEqual(result, ExportResult(-1, 0, 0, True))
            self.assertEqual(sink.calls, [])
            self.assertFalse(path.exists())

    def test_failed_publish_leaves_existing_checkpoint_unchanged(self):
        with tempfile.TemporaryDirectory() as directory:
            checkpoint = FileCheckpoint(Path(directory) / "cursor.json")
            checkpoint.save(20)

            with self.assertRaisesRegex(OSError, "temporary destination failure"):
                export_events(
                    Source([Event(21, "a"), Event(22, "b")]),
                    FailingSink(),
                    checkpoint,
                    batch_size=2,
                )

            self.assertEqual(checkpoint.load(), 20)

    def test_checkpoint_round_trip(self):
        with tempfile.TemporaryDirectory() as directory:
            checkpoint = FileCheckpoint(Path(directory) / "nested" / "cursor.json")
            checkpoint.save(104)
            self.assertEqual(checkpoint.load(), 104)


if __name__ == "__main__":
    unittest.main()
