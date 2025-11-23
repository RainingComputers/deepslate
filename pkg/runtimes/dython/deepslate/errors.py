from typing import Any


class IsolateError:
    def __init__(self, message: str, error: Any | None = None):
        self.message = message
        self.error = error

    def __str__(self) -> str:
        return f"isolate error: {self.message}"


class BlockError:
    def __init__(self, message: str, error: Any | None = None):
        self.message = message
        self.error = error

    def __str__(self) -> str:
        return f"block error: {self.message}"
