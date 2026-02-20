from typing import Any
from dataclasses import dataclass, field
import uuid
import time


@dataclass
class Context:
    vars: dict[str, Any] = field(default_factory=dict)

    def set_var(self, name: str, value: Any) -> None:
        self.vars[name] = value

    def get_var(self, name: str) -> Any:
        return self.vars.get(name)

    def gen_key(self) -> str:
        return str(uuid.uuid4())

    def millis_now(self) -> int:
        return int(time.time() * 1000)
