from datetime import UTC, datetime


def to_utc_text(moment: datetime) -> str:
    """Format a moment the way the database stores it, e.g. 2026-12-15T11:00:00Z"""
    # if the moment has no particular timezone, we simply refuse
    if moment.tzinfo is None:
        raise ValueError("a time without a timezone can't be converted to UTC")
    return moment.astimezone(UTC).strftime("%Y-%m-%dT%H:%M:%SZ")


def utc_now_text() -> str:
    return to_utc_text(datetime.now(UTC))
