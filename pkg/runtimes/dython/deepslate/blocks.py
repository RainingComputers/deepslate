from typing import Protocol, Callable, Any, Union, get_origin, get_args
from dataclasses import dataclass

import msgspec

from deepslate.errors import DSError
from deepslate.types import (
    CheckpointEvent,
    SpawnEvent,
    ChannelCreateEvent,
    ChannelSendEvent,
    ChannelRecvEvent,
    WaitGroupCreateEvent,
    WaitGroupAddEvent,
    WaitGroupDoneEvent,
    WaitGroupWaitEvent,
    MutexCreateEvent,
    MutexAcquireEvent,
    MutexReleaseEvent,
    CheckpointEventNotify,
    SpawnEventNotify,
    ChannelCreateEventNotify,
    ChannelSendEventNotify,
    ChannelRecvEventNotify,
    WaitGroupCreateEventNotify,
    WaitGroupAddEventNotify,
    WaitGroupDoneEventNotify,
    WaitGroupWaitEventNotify,
    MutexCreateEventNotify,
    MutexAcquireEventNotify,
    MutexReleaseEventNotify,
    Context,
    Event,
    EventNotify,
    ser_ctx,
)

StartFunc = Callable[[Context], Event | DSError]
TriggerFunc = Callable[[Context, EventNotify], DSError | None]
CalleeDoneTriggerFunc = Callable[[Context, Context], None]


class ChanRef[T](str):
    pass


class WgRef(str):
    pass


class MutexRef(str):
    pass


class WriteRespFuncRef(Protocol):
    def __call__(self, status: int, data: bytes) -> None: ...


class HttpListenExclHandle(msgspec.Struct):
    body: bytes
    write: WriteRespFuncRef


@dataclass
class Future:
    start: StartFunc
    trigger: TriggerFunc


class Block(Protocol):
    def is_block(self) -> None: ...


@dataclass
class BodyBlock:
    line: int
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class BodyLabeledBlock:
    label: str
    line: int
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class AwaitBlock:
    futs: list[Future]
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class SyncBlock:
    stmt: Callable[[Context], None]
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class RetBlock:
    stmt: Callable[[Context], None]
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class IfBlock:
    expr: Callable[[Context], bool]
    yes: Block
    no: Block
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class PassBlock:
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class GotoBlock:
    name: str
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class CallBlock:
    label: str
    line: int
    program: str
    args: Callable[[Context], dict[str, object]]
    callee_done: CalleeDoneTriggerFunc

    def is_block(self) -> None:
        pass


@dataclass
class ProgramBlock:
    body: Block
    source: str
    name: str

    def is_block(self) -> None:
        pass


def body(line: int, *stmts: Block) -> BodyBlock:
    return BodyBlock(line=line, stmts=list(stmts))


def body_labeled(line: int, label: str, *stmts: Block) -> BodyLabeledBlock:
    return BodyLabeledBlock(label=label, line=line, stmts=list(stmts))


def await_block(line: int, futs: list[tuple[StartFunc, TriggerFunc]]) -> AwaitBlock:
    return AwaitBlock(
        futs=[Future(start=start, trigger=trigger) for start, trigger in futs],
        line=line,
    )


def sync(line: int, stmt: Callable[[Context], None]) -> SyncBlock:
    return SyncBlock(stmt=stmt, line=line)


def ret(line: int, stmt: Callable[[Context], None]) -> RetBlock:
    return RetBlock(stmt=stmt, line=line)


def if_(line: int, expr: Callable[[Context], bool], yes: Block, no: Block) -> IfBlock:
    return IfBlock(expr=expr, yes=yes, no=no, line=line)


def pass_(line: int) -> PassBlock:
    return PassBlock(line=line)


def goto(line: int, name: str) -> GotoBlock:
    return GotoBlock(name=name, line=line)


def impure(
    line: int,
    stmt: Callable[[Context], None],
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        key = "impure-" + ctx.gen_key()

        return CheckpointEvent(id=key)

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, CheckpointEventNotify):
            return DSError("invalid event notify type for CheckpointEvent")

        stmt(ctx)
        return None

    return await_block(line, [(_start, _trigger)])


def sub_program(
    line: int,
    program_name: str,
    args_fn: Callable[[Context], dict[str, object]],
    ret: Callable[[Context, str], None] = lambda ctx, key: None,
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        args = args_fn(ctx)
        child_ctx = Context(vars=args)
        ser_args = ser_ctx(child_ctx)

        key = "spawn-" + program_name + "-" + ctx.gen_key()

        ret(ctx, key)

        return SpawnEvent(
            id=key,
            program=program_name,
            name=key,
            args=ser_args,
        )

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, SpawnEventNotify):
            return DSError("invalid event notify type for SpawnEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def chan(line: int, ret: Callable[[Context, str], None]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        key = "chan-" + ctx.gen_key()

        ret(ctx, key)

        return ChannelCreateEvent(id=key)

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, ChannelCreateEventNotify):
            return DSError("invalid event notify type for ChannelCreateEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def _unwrap_err(type_: Any) -> Any:
    args = get_args(type_)
    if not args:
        return type_

    non_error = tuple(arg for arg in args if arg is not DSError)
    if len(non_error) == len(args):
        return type_

    if len(non_error) == 1:
        return non_error[0]

    return Union[non_error]


def _decode_chan_val(data: bytes, type_: Any) -> Any:
    is_error, body = msgspec.msgpack.decode(data, type=tuple[bool, msgspec.Raw])
    if is_error:
        return DSError(msgspec.msgpack.decode(body, type=str))

    stripped = _unwrap_err(type_)
    origin = get_origin(stripped)
    return msgspec.msgpack.decode(body, type=origin if origin else stripped)


def _encode_chan_val(value: Any) -> bytes:
    if isinstance(value, DSError):
        return msgspec.msgpack.encode((True, value.message))

    return msgspec.msgpack.encode((False, value))


def send(
    line: int,
    id: Callable[[Context], str],
    value: Callable[[Context], Any],
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return ChannelSendEvent(
            id=id(ctx),
            value=_encode_chan_val(value(ctx)),
        )

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, ChannelSendEventNotify):
            return DSError("invalid event notify type for ChannelSendEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def call(
    line: int,
    label: str,
    program: str,
    args: Callable[[Context], dict[str, object]],
    rets: list[Callable[[Context, Context], None]],
) -> CallBlock:
    def _callee_done(ctx: Context, callee_ctx: Context) -> None:
        for ret_fn in rets:
            ret_fn(ctx, callee_ctx)

    return CallBlock(
        label=label,
        line=line,
        program=program,
        args=args,
        callee_done=_callee_done,
    )


def get_return(ctx: Context, idx: int, tparam: type = object) -> Any:
    return ctx.get_var(f"__return_{idx}__", tparam)


def recv_any(
    line: int,
    count: int,
    has_default: bool,
    ids: Callable[[Context], list[str]],
    ret: Callable[[Context, bytes, int], tuple[None, None]],
) -> AwaitBlock:
    def _make_future(idx: int) -> Future:
        def _start(ctx: Context) -> Event:
            return ChannelRecvEvent(id=ids(ctx)[idx])

        def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
            if not isinstance(notify, ChannelRecvEventNotify):
                return DSError("invalid event notify type for ChannelRecvEvent")

            ret(ctx, notify.value, idx)
            return None

        return Future(start=_start, trigger=_trigger)

    futs = [_make_future(i) for i in range(count)]

    if has_default:

        def _default_start(ctx: Context) -> Event:
            return CheckpointEvent(id="select-default-" + ctx.gen_key())

        def _default_trigger(ctx: Context, notify: EventNotify) -> DSError | None:
            ret(ctx, b"", count)
            return None

        futs.append(Future(start=_default_start, trigger=_default_trigger))

    return AwaitBlock(futs=futs, line=line)


def deser(
    line: int,
    data: Callable[[Context], bytes],
    type_: type,
    ret: Callable[[Context, Any], None],
) -> SyncBlock:
    def _stmt(ctx: Context) -> None:
        ret(ctx, _decode_chan_val(data(ctx), type_))

    return sync(line, _stmt)


def recv(
    line: int,
    id: Callable[[Context], str],
    ret: Callable[[Context, Any], None],
    type_: type = object,
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return ChannelRecvEvent(id=id(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, ChannelRecvEventNotify):
            return DSError("invalid event notify type for ChannelRecvEvent")

        ret(ctx, _decode_chan_val(notify.value, type_))
        return None

    return await_block(line, [(_start, _trigger)])


def wait_group(
    line: int,
    value: Callable[[Context], int],
    ret: Callable[[Context, str], None],
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        key = "wg-" + ctx.gen_key()

        ret(ctx, key)

        return WaitGroupCreateEvent(id=key, value=value(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, WaitGroupCreateEventNotify):
            return DSError("invalid event notify type for WaitGroupCreateEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def wait_group_add(
    line: int,
    id: Callable[[Context], str],
    value: Callable[[Context], int],
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return WaitGroupAddEvent(id=id(ctx), value=value(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, WaitGroupAddEventNotify):
            return DSError("invalid event notify type for WaitGroupAddEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def done(line: int, id: Callable[[Context], str]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return WaitGroupDoneEvent(id=id(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, WaitGroupDoneEventNotify):
            return DSError("invalid event notify type for WaitGroupDoneEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def wait(line: int, id: Callable[[Context], str]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return WaitGroupWaitEvent(id=id(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, WaitGroupWaitEventNotify):
            return DSError("invalid event notify type for WaitGroupWaitEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def mutex(line: int, ret: Callable[[Context, str], None]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        key = "mutex-" + ctx.gen_key()

        ret(ctx, key)

        return MutexCreateEvent(id=key)

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, MutexCreateEventNotify):
            return DSError("invalid event notify type for MutexCreateEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def acquire(line: int, id: Callable[[Context], str]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return MutexAcquireEvent(id=id(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, MutexAcquireEventNotify):
            return DSError("invalid event notify type for MutexAcquireEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def release(line: int, id: Callable[[Context], str]) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        return MutexReleaseEvent(id=id(ctx))

    def _trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, MutexReleaseEventNotify):
            return DSError("invalid event notify type for MutexReleaseEvent")
        return None

    return await_block(line, [(_start, _trigger)])


def program(body_blk: Block, source: str, name: str = "") -> ProgramBlock:
    return ProgramBlock(body=body_blk, source=source, name=name)
