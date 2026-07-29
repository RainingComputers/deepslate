from typing import Any, Callable
from datetime import timedelta
import msgspec

from deepslate import libdpsl
from deepslate.constants import _STUB_MSG

from deepslate.blocks import (
    AwaitBlock,
    SyncBlock,
    HttpListenExclHandle,
    WriteRespFuncRef,
    await_block,
    sync,
)
from deepslate.imports import block, pure
from deepslate.errors import DSError
from deepslate.types import (
    Context,
    Event,
    EventNotify,
    HttpRequestEvent,
    HttpListenEvent,
    HttpListenExclEvent,
    TimerEvent,
    HttpListenEventNotify,
    HttpListenExclEventNotify,
    TimerEventNotify,
)

json_encoder = msgspec.json.Encoder()
json_decoder = msgspec.json.Decoder()


def http_listen_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    ret_fn: Callable[[Context, bytes], None],
) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        return HttpListenEvent(
            method=method(ctx),
            url=url(ctx),
        )

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenEventNotify):
            return DSError("invalid event notify type for HttpListenEvent")

        ret_fn(ctx, notify.response)
        return None

    return await_block(line, [(start, trigger)])


@block(http_listen_impl)
def http_listen(
    method: str,
    url: str,
) -> bytes:
    raise NotImplementedError(_STUB_MSG)


def http_listen_excl_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    ret_fn: Callable[[Context, HttpListenExclHandle], None],
) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        return HttpListenExclEvent(
            method=method(ctx),
            url=url(ctx),
        )

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenExclEventNotify):
            return DSError("invalid event notify type for HttpListenExclEvent")

        def write(status: int, data: bytes) -> None:
            libdpsl.listen_write(notify.write_id, status, data)

        ret_fn(ctx, HttpListenExclHandle(body=notify.response, write=write))
        return None

    return await_block(line, [(start, trigger)])


@block(http_listen_excl_impl)
def http_listen_excl(
    method: str,
    url: str,
) -> HttpListenExclHandle:
    raise NotImplementedError(_STUB_MSG)


@pure
def body(handle: HttpListenExclHandle) -> bytes:
    return handle.body


@pure
def writer(handle: HttpListenExclHandle) -> WriteRespFuncRef:
    return handle.write


def http_listen_with_timeout_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    timeout: Callable[[Context], float],
    ret_fn: Callable[[Context, bytes | DSError], None],
) -> AwaitBlock:
    def listen_start(ctx: Context) -> Event | DSError:
        return HttpListenEvent(method=method(ctx), url=url(ctx))

    def listen_trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenEventNotify):
            return DSError("invalid event notify type for HttpListenEvent")

        ret_fn(ctx, notify.response)
        return None

    def timeout_start(ctx: Context) -> Event | DSError:
        dur = timeout(ctx)
        expire = int(dur * 1000) + ctx.millis_now()
        key = "listen-timeout-" + str(timedelta(seconds=dur)) + "-" + ctx.gen_key()

        return TimerEvent(id=key, expire=expire)

    def timeout_trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, TimerEventNotify):
            return DSError("invalid event notify type for TimerEvent")

        ret_fn(ctx, DSError("timeout"))
        return None

    return await_block(
        line,
        [
            (listen_start, listen_trigger),
            (timeout_start, timeout_trigger),
        ],
    )


@block(http_listen_with_timeout_impl)
def http_listen_with_timeout(
    method: str,
    url: str,
    timeout: float,
) -> bytes | DSError:
    raise NotImplementedError(_STUB_MSG)


def http_listen_excl_with_timeout_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    timeout: Callable[[Context], float],
    ret_fn: Callable[[Context, HttpListenExclHandle | DSError], None],
) -> AwaitBlock:
    def listen_start(ctx: Context) -> Event | DSError:
        return HttpListenExclEvent(method=method(ctx), url=url(ctx))

    def listen_trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, HttpListenExclEventNotify):
            return DSError("invalid event notify type for HttpListenExclEvent")

        def write(status: int, data: bytes) -> None:
            libdpsl.listen_write(notify.write_id, status, data)

        ret_fn(ctx, HttpListenExclHandle(body=notify.response, write=write))
        return None

    def timeout_start(ctx: Context) -> Event | DSError:
        dur = timeout(ctx)
        expire = int(dur * 1000) + ctx.millis_now()
        key = "listen-timeout-" + str(timedelta(seconds=dur)) + "-" + ctx.gen_key()

        return TimerEvent(id=key, expire=expire)

    def timeout_trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, TimerEventNotify):
            return DSError("invalid event notify type for TimerEvent")

        ret_fn(ctx, DSError("timeout"))
        return None

    return await_block(
        line,
        [
            (listen_start, listen_trigger),
            (timeout_start, timeout_trigger),
        ],
    )


@block(http_listen_excl_with_timeout_impl)
def http_listen_excl_with_timeout(
    method: str,
    url: str,
    timeout: float,
) -> HttpListenExclHandle | DSError:
    raise NotImplementedError(_STUB_MSG)


def http_request_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    headers: Callable[[Context], dict[str, str]],
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, bytes | DSError], None],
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

    return await_block(line, [(start, trigger)])


@block(http_request_impl)
def http_request(
    method: str,
    url: str,
    headers: dict[str, str],
    data: bytes,
) -> bytes | DSError:
    raise NotImplementedError(_STUB_MSG)


def sleep_impl(
    line: int,
    duration: Callable[[Context], float],
) -> AwaitBlock:
    def start(ctx: Context) -> Event | DSError:
        dur = duration(ctx)
        expire = int(dur * 1000) + ctx.millis_now()
        key = "timer-" + str(timedelta(seconds=dur)) + "-" + ctx.gen_key()

        return TimerEvent(id=key, expire=expire)

    def trigger(ctx: Context, notify: EventNotify) -> DSError | None:
        if not isinstance(notify, TimerEventNotify):
            return DSError("invalid event notify type for TimerEvent")

        if notify.err is not None:
            return DSError(notify.err)

        return None

    return await_block(line, [(start, trigger)])


@block(sleep_impl)
def sleep(duration: float) -> None:
    raise NotImplementedError(_STUB_MSG)


def json_marshal_impl(
    line: int,
    value: Callable[[Context], Any],
    ret_fn: Callable[[Context, bytes | DSError], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        v = value(ctx)

        try:
            ret_fn(ctx, json_encoder.encode(v))
        except Exception as e:
            ret_fn(ctx, DSError(str(e), error=e))

    return sync(line, stmt)


@block(json_marshal_impl)
def json_marshal(value: Any) -> bytes | DSError:
    raise NotImplementedError(_STUB_MSG)


def json_unmarshal_impl[T](
    line: int,
    data: Callable[[Context], bytes],
    tparam: type[T],
    ret_fn: Callable[[Context, T | DSError], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        bytes_data = data(ctx)

        try:
            ret_fn(ctx, msgspec.json.decode(bytes_data, type=tparam))
        except Exception as e:
            ret_fn(ctx, DSError(str(e), error=e))

    return sync(line, stmt)


@block(json_unmarshal_impl)
def json_unmarshal[T](
    serialized: bytes,
    tparam: type[T] = type(None),  # type: ignore[assignment]
) -> T | DSError:
    raise NotImplementedError(_STUB_MSG)
