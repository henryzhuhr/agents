"""Public API for the example library."""

__all__ = ["greet"]


def greet(name: str) -> str:
    """Return a greeting for the given name."""
    return f"Hello, {name}!"
