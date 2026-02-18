from typing import Any, Callable
from datetime import timedelta
import json

from deepslate.blocks import (
    AwaitBlock,
    SyncBlock,
    await_block,
    sync,
)
from deepslate.imports import block
from deepslate.errors import DSError
from deepslate.types import (
    Context,
    Event,
    EventNotify,
    HttpRequestEvent,
    HttpListenEvent,
    TimerEvent,
    HttpListenEventNotify,
    TimerEventNotify,
)


def http_listen_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    ret_fn: Callable[[Context, bytes | DSError], None],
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

    return await_block(line, start, trigger)


@block(http_listen_impl)
def http_listen(
    method: str,
    url: str,
) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def http_request_impl(
    line: int,
    method: Callable[[Context], str],
    url: Callable[[Context], str],
    headers: Callable[[Context], dict[str, str] | None],
    data: Callable[[Context], bytes | None],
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

    return await_block(line, start, trigger)


@block(http_request_impl)
def http_request(
    method: str,
    url: str,
    headers: dict[str, str] | None,
    data: bytes | None,
) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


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

    return await_block(line, start, trigger)


@block(sleep_impl)
def sleep(duration: float) -> None:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_marshal_impl(
    line: int,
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

    return sync(line, stmt)


@block(json_marshal_impl)
def json_marshal(value: Any) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_unmarshal_impl[T](
    line: int,
    data: Callable[[Context], bytes],
    ret_fn: Callable[[Context, T | DSError], None],
) -> SyncBlock:
    def stmt(ctx: Context) -> None:
        bytes_data = data(ctx)
        try:
            result = json.loads(bytes_data.decode())
            ret_fn(ctx, result)
        except Exception as e:
            ret_fn(ctx, DSError(str(e), error=e))

    return sync(line, stmt)


@block(json_unmarshal_impl)
def json_unmarshal[T](serialized: bytes) -> T | DSError:  # type: ignore[type-var]
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )
