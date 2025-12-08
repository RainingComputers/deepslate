from typing import Protocol, Any
from dataclasses import dataclass, field
import uuid
import time

from deepslate import libdpsl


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


class Event(Protocol):
    def key(self) -> str: ...


@dataclass
class HttpRequestEvent:
    method: str
    url: str
    headers: dict[str, str] | None
    data: bytes | None

    def key(self) -> str:
        return self.url


@dataclass
class HttpListenEvent:
    method: str
    url: str

    def key(self) -> str:
        return self.url


@dataclass
class TimerEvent:
    id: str
    expire: int

    def key(self) -> str:
        return self.id


class EventNotify(Protocol):
    def target(self) -> int: ...

    def index(self) -> int: ...


@dataclass
class HttpListenEventNotify:
    targ: int
    idx: int
    response: bytes
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class TimerEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class PlatformNotification:
    ack_id: int
    id: int
    pc: int
    line: int
    tick: int
    program: str
    arrival: int
    ctx: Context
    notify: EventNotify | None


def new_postgres(
    id: int, dburl: str, addr: str, interval: int, timer_res: int, limit: int
) -> int:
    return libdpsl.new_postgres(id, dburl, addr, interval, timer_res, limit)


def shutdown_platform(platform: int) -> None:
    libdpsl.close_handle(platform)
