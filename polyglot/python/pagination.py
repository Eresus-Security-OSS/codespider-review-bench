from collections.abc import Iterable

Event = tuple[int, str]


def page(events: Iterable[Event], after: Event | None, limit: int) -> list[Event]:
    """Return the next slice of a fixed event stream, ordered by time and ID."""
    return sorted(event for event in events if after is None or event[0] > after[0])[:limit]
