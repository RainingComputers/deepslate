from typing import Any, get_origin
from dataclasses import dataclass, field
import uuid
import time

from deepslate.serde import msgpack_decode


@dataclass
class Context:
    vars: dict[str, Any] = field(default_factory=dict)
    vars_ser: dict[str, bytes] = field(default_factory=dict)
    vars_volatile: dict[str, Any] = field(default_factory=dict)

    def set_var(self, name: str, value: Any) -> Any:
        self.vars[name] = value

    def set_volatile_var(self, name: str, value: Any) -> Any:
        self.vars_volatile[name] = value

    def get_volatile_var(self, name: str) -> Any:
        if name not in self.vars_volatile:
            raise NameError(f"variable '{name}' is not defined")

        return self.vars_volatile[name]

    def get_var(self, name: str, tparam: type = object) -> Any:
        if name in self.vars:
            return self.vars[name]

        data = self.vars_ser.get(name)
        if data is None:
            raise NameError(f"variable '{name}' is not defined")

        origin = get_origin(tparam)
        value: Any = msgpack_decode(data, origin if origin else tparam)

        self.vars[name] = value

        return value

    def gen_key(self) -> str:
        return str(uuid.uuid4())

    def millis_now(self) -> int:
        return int(time.time() * 1000)
