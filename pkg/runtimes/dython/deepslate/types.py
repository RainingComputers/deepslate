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


@dataclass
class EventNotifyUnion:
    type: str
    targ: int
    idx: int
    url: str
    id: str
    response: bytes
    err: str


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


def _uninter_event_notify(u: EventNotifyUnion | None) -> EventNotify | None:
    if u is None:
        return None

    if u.type == "HttpListenEventNotify":
        return HttpListenEventNotify(
            targ=u.targ,
            idx=u.idx,
            response=u.response,
            err=u.err if u.err else None,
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

    return None


def ser_ctx(ctx: Context) -> bytes:
    nctx = _inter_context(ctx.vars)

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
        _uninter_event_notify(notify_union),
    )
