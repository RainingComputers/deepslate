from typing import Any, get_origin
from dataclasses import dataclass, field
import uuid
import time

import msgspec


@dataclass
class Context:
    vars: dict[str, Any] = field(default_factory=dict)
    vars_ser: dict[str, bytes] = field(default_factory=dict)

    def set_var(self, name: str, value: Any) -> None:
        self.vars[name] = value

    def get_var(self, name: str, tparam: type = object) -> Any:
        if name in self.vars:
            return self.vars[name]

        data = self.vars_ser.get(name)
        if data is None:
            raise NameError(f"variable '{name}' is not defined")

        origin = get_origin(tparam)
        value: Any = msgspec.msgpack.decode(data, type=origin if origin else tparam)

        self.vars[name] = value

        return value

    def gen_key(self) -> str:
        return str(uuid.uuid4())

    def millis_now(self) -> int:
        return int(time.time() * 1000)
