from enum import IntEnum
from typing import Protocol, Any, Optional
from dataclasses import dataclass, field

import msgspec

from deepslate.context import Context
from deepslate.errors import DSError

msgpack_encoder = msgspec.msgpack.Encoder()
msgpack_decoder = msgspec.msgpack.Decoder()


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
class HttpListenExclEvent:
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


@dataclass
class CheckpointEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class SpawnEvent:
    id: str
    program: str
    name: str
    args: bytes

    def key(self) -> str:
        return self.id


@dataclass
class ChannelCreateEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class ChannelSendEvent:
    id: str
    value: bytes

    def key(self) -> str:
        return self.id


@dataclass
class ChannelRecvEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class WaitGroupCreateEvent:
    id: str
    value: int

    def key(self) -> str:
        return self.id


@dataclass
class WaitGroupAddEvent:
    id: str
    value: int

    def key(self) -> str:
        return self.id


@dataclass
class WaitGroupDoneEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class WaitGroupWaitEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class MutexCreateEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class MutexAcquireEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class MutexReleaseEvent:
    id: str

    def key(self) -> str:
        return self.id


@dataclass
class JoinEvent:
    id: str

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
class HttpListenExclEventNotify:
    targ: int
    idx: int
    response: bytes
    write_id: int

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
class CheckpointEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class SpawnEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class ChannelCreateEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class ChannelSendEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class ChannelRecvEventNotify:
    targ: int
    idx: int
    value: bytes
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class WaitGroupCreateEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class WaitGroupAddEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class WaitGroupDoneEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class WaitGroupWaitEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class MutexCreateEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class MutexAcquireEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class MutexReleaseEventNotify:
    targ: int
    idx: int
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class JoinEventNotify:
    targ: int
    idx: int
    ctx: "Context"
    err: str | None

    def target(self) -> int:
        return self.targ

    def index(self) -> int:
        return self.idx


@dataclass
class NormContext:
    ints: dict[str, int] = field(default_factory=dict)
    bools: dict[str, bool] = field(default_factory=dict)
    strs: dict[str, str] = field(default_factory=dict)
    floats: dict[str, float] = field(default_factory=dict)
    bytes_: dict[str, bytes] = field(default_factory=dict)
    errors: dict[str, str | None] = field(default_factory=dict)
    structs: dict[str, bytes] = field(default_factory=dict)


@dataclass
class EventUnion:
    type: str = ""
    method: str = ""
    url: str = ""
    headers: dict[str, str] = field(default_factory=dict)
    data: bytes = b""
    id: str = ""
    expire: int = 0
    program: str = ""
    name: str = ""
    args: bytes = b""
    value: int = 0
    val_bytes: bytes = b""


@dataclass
class EventNotifyUnion:
    type: str
    targ: int
    idx: int
    url: str
    id: str
    response: bytes
    err: str
    value: bytes = b""
    ctx: bytes = b""


def _inter_context(vars_: dict[str, Any]) -> NormContext:
    nctx = NormContext()

    for name, value in vars_.items():
        if isinstance(value, bool):
            nctx.bools[name] = value
        elif isinstance(value, int):
            nctx.ints[name] = value
        elif isinstance(value, DSError):
            nctx.errors[name] = value.message
        elif isinstance(value, str):
            nctx.strs[name] = value
        elif isinstance(value, float):
            nctx.floats[name] = value
        elif isinstance(value, bytes):
            nctx.bytes_[name] = value
        elif value is None:
            nctx.errors[name] = None
        else:
            data = msgpack_encoder.encode(value)
            nctx.structs[name] = data

    return nctx


def _inter_events(events: list[Event]) -> list[EventUnion]:
    result: list[EventUnion] = []

    for event in events:
        if isinstance(event, HttpRequestEvent):
            result.append(
                EventUnion(
                    type="HttpRequestEvent",
                    method=event.method,
                    url=event.url,
                    headers=event.headers if event.headers else {},
                    data=event.data if event.data else b"",
                )
            )

        elif isinstance(event, HttpListenEvent):
            result.append(
                EventUnion(
                    type="HttpListenEvent",
                    method=event.method,
                    url=event.url,
                )
            )

        elif isinstance(event, HttpListenExclEvent):
            result.append(
                EventUnion(
                    type="HttpListenExclEvent",
                    method=event.method,
                    url=event.url,
                )
            )

        elif isinstance(event, TimerEvent):
            result.append(
                EventUnion(
                    type="TimerEvent",
                    id=event.id,
                    expire=event.expire,
                )
            )

        elif isinstance(event, CheckpointEvent):
            result.append(
                EventUnion(
                    type="CheckpointEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, SpawnEvent):
            result.append(
                EventUnion(
                    type="SpawnEvent",
                    id=event.id,
                    program=event.program,
                    name=event.name,
                    args=event.args,
                )
            )

        elif isinstance(event, ChannelCreateEvent):
            result.append(
                EventUnion(
                    type="ChannelCreateEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, ChannelSendEvent):
            result.append(
                EventUnion(
                    type="ChannelSendEvent",
                    id=event.id,
                    val_bytes=event.value,
                )
            )

        elif isinstance(event, ChannelRecvEvent):
            result.append(
                EventUnion(
                    type="ChannelRecvEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, WaitGroupCreateEvent):
            result.append(
                EventUnion(
                    type="WaitGroupCreateEvent",
                    id=event.id,
                    value=event.value,
                )
            )

        elif isinstance(event, WaitGroupAddEvent):
            result.append(
                EventUnion(
                    type="WaitGroupAddEvent",
                    id=event.id,
                    value=event.value,
                )
            )

        elif isinstance(event, WaitGroupDoneEvent):
            result.append(
                EventUnion(
                    type="WaitGroupDoneEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, WaitGroupWaitEvent):
            result.append(
                EventUnion(
                    type="WaitGroupWaitEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, MutexCreateEvent):
            result.append(
                EventUnion(
                    type="MutexCreateEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, MutexAcquireEvent):
            result.append(
                EventUnion(
                    type="MutexAcquireEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, MutexReleaseEvent):
            result.append(
                EventUnion(
                    type="MutexReleaseEvent",
                    id=event.id,
                )
            )

        elif isinstance(event, JoinEvent):
            result.append(
                EventUnion(
                    type="JoinEvent",
                    id=event.id,
                )
            )

    return result


def _uninter_context(
    nctx: NormContext,
) -> tuple[dict[str, Any], dict[str, bytes]]:
    vars_: dict[str, Any] = {}
    vars_.update(nctx.ints)
    vars_.update(nctx.bools)
    vars_.update(nctx.strs)
    vars_.update(nctx.floats)
    vars_.update(nctx.bytes_)

    for k, v in nctx.errors.items():
        if v is None:
            vars_[k] = None
        else:
            vars_[k] = DSError(v)

    return vars_, nctx.structs


def _uninter_event_notify(
    u: EventNotifyUnion | None, write_id: int = 0
) -> EventNotify | None:
    if u is None:
        return None

    if u.type == "HttpListenEventNotify":
        return HttpListenEventNotify(
            targ=u.targ,
            idx=u.idx,
            response=u.response,
            err=u.err if u.err else None,
        )

    if u.type == "HttpListenExclEventNotify":
        return HttpListenExclEventNotify(
            targ=u.targ,
            idx=u.idx,
            response=u.response,
            write_id=write_id,
        )

    if u.type == "TimerEventNotify":
        return TimerEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "CheckpointEventNotify":
        return CheckpointEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "SpawnEventNotify":
        return SpawnEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "ChannelCreateEventNotify":
        return ChannelCreateEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "ChannelSendEventNotify":
        return ChannelSendEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "ChannelRecvEventNotify":
        return ChannelRecvEventNotify(
            targ=u.targ,
            idx=u.idx,
            value=u.value,
            err=u.err if u.err else None,
        )

    if u.type == "WaitGroupCreateEventNotify":
        return WaitGroupCreateEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "WaitGroupAddEventNotify":
        return WaitGroupAddEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "WaitGroupDoneEventNotify":
        return WaitGroupDoneEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "WaitGroupWaitEventNotify":
        return WaitGroupWaitEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "MutexCreateEventNotify":
        return MutexCreateEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "MutexAcquireEventNotify":
        return MutexAcquireEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "MutexReleaseEventNotify":
        return MutexReleaseEventNotify(
            targ=u.targ,
            idx=u.idx,
            err=u.err if u.err else None,
        )

    if u.type == "JoinEventNotify":
        return JoinEventNotify(
            targ=u.targ,
            idx=u.idx,
            ctx=deser_ctx(u.ctx) if u.ctx else Context(),
            err=u.err if u.err else None,
        )

    return None


def ser_ctx(ctx: Context) -> bytes:
    nctx = _inter_context(ctx.vars)

    for name, raw in ctx.vars_ser.items():
        if name not in ctx.vars:
            nctx.structs[name] = raw

    data = {
        "ints": nctx.ints,
        "bools": nctx.bools,
        "strs": nctx.strs,
        "floats": nctx.floats,
        "bytes": nctx.bytes_,
        "errors": nctx.errors,
        "structs": nctx.structs,
    }

    return msgpack_encoder.encode(data)


def ser_events(events: list[Event]) -> bytes:
    if len(events) == 0:
        return b""

    unions = _inter_events(events)

    data = []
    for u in unions:
        d: dict[str, Any] = {"type": u.type}

        if u.method:
            d["method"] = u.method
        if u.url:
            d["url"] = u.url
        if u.headers:
            d["headers"] = u.headers
        if u.data:
            d["data"] = u.data
        if u.id:
            d["id"] = u.id
        if u.expire:
            d["expire"] = u.expire
        if u.program:
            d["program"] = u.program
        if u.name:
            d["name"] = u.name
        if u.args:
            d["args"] = u.args
        if u.value:
            d["value"] = u.value
        if u.val_bytes:
            d["val_bytes"] = u.val_bytes

        data.append(d)

    return msgpack_encoder.encode(data)


def deser_ctx(data: bytes) -> Context:
    if len(data) == 0:
        return Context()

    raw = msgpack_decoder.decode(data)

    nctx = NormContext(
        ints=raw.get("ints", {}),
        bools=raw.get("bools", {}),
        strs=raw.get("strs", {}),
        floats=raw.get("floats", {}),
        bytes_=raw.get("bytes", {}),
        errors=raw.get("errors", {}),
        structs=raw.get("structs", {}),
    )

    vars_, vars_ser = _uninter_context(nctx)

    return Context(vars=vars_, vars_ser=vars_ser)


class FuncType(IntEnum):
    PURE = 0
    IMPURE = 1
    BLOCK = 2
    PROGRAM = 3


@dataclass
class FuncMetadata:
    func_type: FuncType
    err: str
    args: list[str] = field(default_factory=list)
    arg_names: list[str] = field(default_factory=list)
    ret: str = ""
    type_arg: str = ""
    impl_name: str = ""


@dataclass
class FuncMetadataOptional:
    ok: bool
    metadata: Optional[FuncMetadata]


def ser_func_metadata_optional(meta: FuncMetadataOptional) -> bytes:
    return msgpack_encoder.encode(
        {
            "ok": meta.ok,
            "metadata": (
                {
                    "func_type": meta.metadata.func_type,
                    "err": meta.metadata.err,
                    "args": meta.metadata.args,
                    "arg_names": meta.metadata.arg_names,
                    "ret": [meta.metadata.ret] if meta.metadata.ret else [],
                    "type_arg": meta.metadata.type_arg,
                    "impl_name": meta.metadata.impl_name,
                }
                if meta.metadata is not None
                else {}
            ),
        }
    )


def deser_notification(
    data: bytes,
) -> tuple[int, int, int, int, int, str, int, Context, EventNotify | None]:
    raw = msgpack_decoder.decode(data)

    notify_raw = raw.get("notify")
    notify_union: EventNotifyUnion | None = None

    if notify_raw is not None:
        notify_union = EventNotifyUnion(
            type=notify_raw.get("type", ""),
            targ=notify_raw.get("targ", 0),
            idx=notify_raw.get("idx", 0),
            url=notify_raw.get("url", ""),
            id=notify_raw.get("id", ""),
            response=notify_raw.get("response", b""),
            err=notify_raw.get("err", ""),
            value=notify_raw.get("value", b""),
            ctx=notify_raw.get("ctx", b""),
        )

    ctx_bytes = raw.get("ctx", b"")
    ctx = deser_ctx(ctx_bytes) if ctx_bytes else Context()

    return (
        raw.get("ack_id", 0),
        raw.get("id", 0),
        raw.get("pc", 0),
        raw.get("line", 0),
        raw.get("tick", 0),
        raw.get("program", ""),
        raw.get("arrival", 0),
        ctx,
        _uninter_event_notify(notify_union, raw.get("write_id", 0)),
    )
