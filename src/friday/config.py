import os
from dataclasses import dataclass
from pathlib import Path
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

from friday.errors import FridayError


class ConfigError(FridayError):
    """A setting is missing or invalid."""


@dataclass(frozen=True)
class Config:
    api_key: str
    db_path: Path
    base_url: str
    model: str
    timezone: ZoneInfo


def load_config() -> Config:
    api_key = os.environ.get("DASHSCOPE_API_KEY", "")
    if not api_key:
        raise ConfigError("DASHSCOPE_API_KEY environment variable is not set.")

    try:
        timezone = ZoneInfo("Asia/Singapore")
    except ZoneInfoNotFoundError as err:
        raise ConfigError("unknown timezone: Asia/Singapore") from err

    return Config(
        api_key=api_key,
        # Unix convention: a project holds data in a dot folder in the home directory
        db_path=Path.home() / ".friday" / "friday.db",
        base_url="https://dashscope-intl.aliyuncs.com/apps/anthropic",
        model="qwen3.7-flash",
        timezone=timezone,
    )
