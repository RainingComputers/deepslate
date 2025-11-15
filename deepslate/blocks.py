from typing import Protocol, Any, Callable, Optional
from dataclasses import dataclass
import json

from deepslate.errors import BlockError


class Context(Protocol):
    def set_var(self, name: str, value: Any) -> None: ...

    def get_var(self, name: str) -> Any: ...

    def create_channel(self, *args: Any) -> str: ...

    def gen_key(self) -> str: ...

    def millis_now(self) -> int: ...


class Event(Protocol):
    def key(self) -> str: ...


@dataclass
class HttpRequestEvent:
    method: str
    url: str
    headers: dict[str, str]
    data: bytes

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
    err: Optional[str]

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class TimerEventNotify:
    targ: int
    idx: int
    err: str

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


StartFunc = Callable[[Context], tuple[Event, Optional[BlockError]]]
TriggerFunc = Callable[[Context, EventNotify], Optional[BlockError]]


@dataclass
class Future:
    start: StartFunc
    trigger: TriggerFunc


class Block(Protocol):
    def is_block(self) -> None: ...


@dataclass
class BodyBlock:
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class BodyLabeledBlock:
    label: str
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class AwaitBlock:
    fut: Future

    def is_block(self) -> None:
        pass


@dataclass
class SyncBlock:
    stmt: Callable[[Context], None]

    def is_block(self) -> None:
        pass


@dataclass
class RetBlock:
    stmt: Callable[[Context], None]

    def is_block(self) -> None:
        pass


@dataclass
class IfBlock:
    expr: Callable[[Context], bool]
    yes: Block
    no: Block

    def is_block(self) -> None:
        pass


@dataclass
class PassBlock:
    def is_block(self) -> None:
        pass


@dataclass
class GotoBlock:
    name: str

    def is_block(self) -> None:
        pass


@dataclass
class ProgramBlock:
    body: Block

    def is_block(self) -> None:
        pass


def body(*stmts: Block) -> BodyBlock:
    return BodyBlock(stmts=list(stmts))


def body_labeled(label: str, *stmts: Block) -> BodyLabeledBlock:
    return BodyLabeledBlock(label=label, stmts=list(stmts))


def await_block(start: StartFunc, trigger: TriggerFunc) -> AwaitBlock:
    return AwaitBlock(fut=Future(start=start, trigger=trigger))


def sync(stmt: Callable[[Context], None]) -> SyncBlock:
    return SyncBlock(stmt=stmt)


def ret(stmt: Callable[[Context], None]) -> RetBlock:
    return RetBlock(stmt=stmt)


def if_block(expr: Callable[[Context], bool], yes: Block, no: Block) -> IfBlock:
    return IfBlock(expr=expr, yes=yes, no=no)


def pass_block() -> PassBlock:
    return PassBlock()


def goto(name: str) -> GotoBlock:
    return GotoBlock(name=name)


def program(body_blk: Block) -> ProgramBlock:
    return ProgramBlock(body=body_blk)


def err_cast(v: Any) -> Optional[BlockError]:
    if v is None:
        return None

    return v


def http_listen(
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    ret_fn: Callable[[Context, Optional[bytes], Optional[BlockError]], None],
) -> AwaitBlock:
    def start(ctx: Context) -> tuple[Event, Optional[BlockError]]:
        return (
            HttpListenEvent(
                method=method(ctx),
                url=url(ctx),
            ),
            None,
        )

    def trigger(ctx: Context, notify: EventNotify) -> Optional[BlockError]:
        if not isinstance(notify, HttpListenEventNotify):
            return BlockError("invalid event notify type for HttpListenEvent")

        if notify.err is not None:
            ret_fn(ctx, None, BlockError(notify.err))
            return None

        ret_fn(ctx, notify.response, None)
        return None

    return await_block(start, trigger)


def http_request(
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    headers: Callable[[Context], dict[str, str]],
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, Optional[bytes], Optional[BlockError]], None],
) -> AwaitBlock:
    def start(ctx: Context) -> tuple[Event, Optional[BlockError]]:
        return (
            HttpRequestEvent(
                method=method(ctx),
                url=url(ctx),
                headers=headers(ctx),
                data=data(ctx),
            ),
            None,
        )

    def trigger(ctx: Context, notify: EventNotify) -> Optional[BlockError]:
        if not isinstance(notify, HttpListenEventNotify):
            return BlockError("invalid event notify type for HttpRequestEvent")

        if notify.err is not None:
            ret_fn(ctx, None, BlockError(notify.err))
            return None

        ret_fn(ctx, notify.response, None)
        return None

    return await_block(start, trigger)


def sleep(duration: Callable[[Context], float]) -> AwaitBlock:
    def start(ctx: Context) -> tuple[Event, Optional[BlockError]]:
        dur = duration(ctx)
        expire = int(dur * 1000) + ctx.millis_now()
        key = ctx.gen_key()

        return TimerEvent(id=key, expire=expire), None

    def trigger(ctx: Context, notify: EventNotify) -> Optional[BlockError]:
        if not isinstance(notify, TimerEventNotify):
            return BlockError("invalid event notify type for TimerEvent")

        if notify.err is not None and notify.err != "":
            return BlockError(notify.err)

        return None

    return await_block(start, trigger)


def json_marshal(
    value: Callable[[Context], Any],
    ret_fn: Callable[[Context, Optional[bytes], Optional[BlockError]], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        v = value(ctx)
        try:
            bytes_result = json.dumps(v).encode()
            ret_fn(ctx, bytes_result, None)
        except Exception as e:
            ret_fn(ctx, None, BlockError(str(e), error=e))

    return sync(stmt)


def json_unmarshal(
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, Any, Optional[BlockError]], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        bytes_data = data(ctx)
        try:
            result = json.loads(bytes_data.decode())
            ret_fn(ctx, result, None)
        except Exception as e:
            ret_fn(ctx, None, BlockError(str(e), error=e))

    return sync(stmt)
