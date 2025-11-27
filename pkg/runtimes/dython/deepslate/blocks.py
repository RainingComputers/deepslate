from typing import Protocol, Any, Callable
from dataclasses import dataclass
import json

from deepslate.errors import DSError


class Context(Protocol):
    def set_var(self, name: str, value: Any) -> None:
        ...

    def get_var(self, name: str) -> Any:
        ...

    def gen_key(self) -> str:
        ...

    def millis_now(self) -> int:
        ...


class Event(Protocol):
    def key(self) -> str:
        ...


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
    def target(self) -> int:
        ...

    def index(self) -> int:
        ...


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


StartFunc = Callable[[Context], Event | DSError]
TriggerFunc = Callable[[Context, EventNotify], DSError | None]


@dataclass
class Future:
    start: StartFunc
    trigger: TriggerFunc


class Block(Protocol):
    def is_block(self) -> None:
        ...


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
    line: int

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
    source: str

    def is_block(self) -> None:
        pass


def body(*stmts: Block) -> BodyBlock:
    return BodyBlock(stmts=list(stmts))


def body_labeled(label: str, *stmts: Block) -> BodyLabeledBlock:
    return BodyLabeledBlock(label=label, stmts=list(stmts))


def await_block(start: StartFunc, trigger: TriggerFunc, line: int) -> AwaitBlock:
    return AwaitBlock(fut=Future(start=start, trigger=trigger), line=line)


def sync(stmt: Callable[[Context], None]) -> SyncBlock:
    return SyncBlock(stmt=stmt)


def ret(stmt: Callable[[Context], None]) -> RetBlock:
    return RetBlock(stmt=stmt)


def if_(expr: Callable[[Context], bool], yes: Block, no: Block) -> IfBlock:
    return IfBlock(expr=expr, yes=yes, no=no)


def pass_block() -> PassBlock:
    return PassBlock()


def goto(name: str) -> GotoBlock:
    return GotoBlock(name=name)


def program(body_blk: Block, source: str) -> ProgramBlock:
    return ProgramBlock(body=body_blk, source=source)


def err_cast(v: Any) -> DSError | None:
    if v is None:
        return None

    return v


def http_listen(
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    ret_fn: Callable[[Context, bytes | DSError], None],
    line: int,
) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        return HttpListenEvent(
            method=method(ctx),
            url=url(ctx),
        )

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenEventNotify):
            return DSError("invalid event notify type for HttpListenEvent")

        if notify.err is not None:
            ret_fn(ctx, DSError(notify.err))
            return None

        ret_fn(ctx, notify.response)
        return None

    return await_block(start, trigger, line)


def http_request(
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    headers: Callable[[Context], dict[str, str]],
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, bytes | DSError], None],
    line: int,
) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        return HttpRequestEvent(
            method=method(ctx),
            url=url(ctx),
            headers=headers(ctx),
            data=data(ctx),
        )

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenEventNotify):
            return DSError("invalid event notify type for HttpRequestEvent")

        if notify.err is not None:
            ret_fn(ctx, DSError(notify.err))
            return None

        ret_fn(ctx, notify.response)
        return None

    return await_block(start, trigger, line)


def sleep(duration: Callable[[Context], float], line: int) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        dur = duration(ctx)
        expire = int(dur * 1000) + ctx.millis_now()
        key = "timer-" + ctx.gen_key()

        return TimerEvent(id=key, expire=expire)

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, TimerEventNotify):
            return DSError("invalid event notify type for TimerEvent")

        if notify.err is not None:
            return DSError(notify.err)

        return None

    return await_block(start, trigger, line)


def json_marshal(
    value: Callable[[Context], Any],
    ret_fn: Callable[[Context, bytes | DSError], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        v = value(ctx)
        try:
            bytes_result = json.dumps(v).encode()
            ret_fn(ctx, bytes_result)
        except Exception as e:
            ret_fn(ctx, DSError(str(e), error=e))

    return sync(stmt)


def json_unmarshal(
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, Any | DSError], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        bytes_data = data(ctx)
        try:
            result = json.loads(bytes_data.decode())
            ret_fn(ctx, result)
        except Exception as e:
            ret_fn(ctx, DSError(str(e), error=e))

    return sync(stmt)
