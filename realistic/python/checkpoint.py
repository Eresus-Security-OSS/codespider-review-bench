import json
import os
from pathlib import Path
from tempfile import NamedTemporaryFile


class FileCheckpoint:
    """Persist one event sequence atomically; -1 means nothing was exported."""

    def __init__(self, path: str | Path) -> None:
        self.path = Path(path)

    def load(self) -> int:
        try:
            document = json.loads(self.path.read_text(encoding="utf-8"))
        except FileNotFoundError:
            return -1
        sequence = document.get("sequence") if isinstance(document, dict) else None
        if type(sequence) is not int or sequence < -1:
            raise ValueError("checkpoint must contain an integer sequence")
        return sequence

    def save(self, sequence: int) -> None:
        if type(sequence) is not int or sequence < -1:
            raise ValueError("checkpoint sequence must be an integer >= -1")
        self.path.parent.mkdir(parents=True, exist_ok=True)
        temporary: Path | None = None
        try:
            with NamedTemporaryFile(
                mode="w", encoding="utf-8", dir=self.path.parent, delete=False
            ) as handle:
                temporary = Path(handle.name)
                json.dump({"sequence": sequence}, handle)
                handle.write("\n")
            os.replace(temporary, self.path)
        finally:
            if temporary is not None:
                temporary.unlink(missing_ok=True)
