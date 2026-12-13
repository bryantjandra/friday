import argparse
import sys
from importlib.metadata import version

from friday.config import load_config
from friday.errors import FridayError


def main() -> int:
    parser = argparse.ArgumentParser(
        prog="friday", description="a terminal-based personal AI agent."
    )

    parser.add_argument(
        "prompt",
        nargs="?",
        help="what to ask, e.g. 'remind me to call my brother at 8pm'",
    )

    parser.add_argument(
        "--version", action="version", version=f"friday {version('friday')}"
    )

    args = parser.parse_args()

    if args.prompt is None:
        parser.print_help()
        return 0

    try:
        run_prompt(args.prompt)
    except FridayError as err:
        print(f"error: {err}", file=sys.stderr)
        return 1
    return 0


def run_prompt(prompt: str) -> None:
    config = load_config()
    print(f"prompt: {prompt}")
    print(f"model: {config.model}")
    print(f"database: {config.db_path}")
    print(f"timezone: {config.timezone.key}")
