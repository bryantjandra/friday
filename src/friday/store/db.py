import sqlite3
from pathlib import Path

from friday.errors import FridayError


class StoreError(FridayError):
    """The database couldn't be opened or setup."""


def connect(path: Path) -> sqlite3.Connection:
    """Open the DB at path, creating any files and folders if needed"""
    try:
        # 0o700 means only you can read, write, or open this folder
        path.parent.mkdir(mode=0o700, exist_ok=True, parents=True)
        conn = sqlite3.connect(path, autocommit=True)

        # allows us to read a row's column by name: row["title"]
        conn.row_factory = sqlite3.Row

        # WAL mode (reads and writes dont block each other)
        conn.execute("PRAGMA journal_mode=WAL")

    except (OSError, sqlite3.Error) as err:
        raise StoreError(f"database could not be opened at {path}: {err}") from err

    return conn


def migrate(conn: sqlite3.Connection) -> None:
    """Create the tables if they don't exist"""
    try:
        conn.execute("""
        CREATE TABLE IF NOT EXISTS reminders(
            id  INTEGER PRIMARY KEY,
            title   TEXT NOT NULL,
            due_at  TIMESTAMP NOT NULL,
            completed   BOOLEAN DEFAULT 0,
            created_at TIMESTAMP NOT NULL
        )""")
    except sqlite3.Error as err:
        raise StoreError(f"database tables could not be created: {err}") from err
