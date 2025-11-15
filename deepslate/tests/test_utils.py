import time
from typing import Any

from deepslate.blocks import Context


class _TestContext:
    def __init__(self) -> None:
        self.vars: dict[str, Any] = {}

    def set_var(self, name: str, value: Any) -> None:
        self.vars[name] = value

    def get_var(self, name: str) -> Any:
        return self.vars.get(name)

    def create_channel(self, *args: Any) -> str:
        raise NotImplementedError("channels are not implemented")

    def gen_key(self) -> str:
        return str(time.time_ns())

    def millis_now(self) -> int:
        return int(time.time() * 1000)


def new_test_context() -> Context:
    return _TestContext()
