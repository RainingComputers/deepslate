from typing import Callable, Any
import logging
import threading

import msgspec

from deepslate import libdpsl
from deepslate.blocks import ProgramBlock
from deepslate.types import (
    Context,
    Event,
    ser_ctx,
    ser_events,
    deser_ctx,
    deser_notification,
)
from deepslate.compiler import compile, Instruction
from deepslate.isolate import new_isolate
from deepslate.errors import IsolateError

logger = logging.getLogger(__name__)


def _worker(
    listen_handle: int,
    platform_handle: int,
    programs: dict[str, list[Instruction]],
    sources: dict[str, str],
    shutdown_event: threading.Event,
) -> None:
    while not shutdown_event.is_set():
        try:
            result_bytes = libdpsl.listen_recv(listen_handle)
        except libdpsl.PlatformShutdownError:
            continue
        except libdpsl.PlatformError as error:
            _log_error(error)
            continue

        (
            ack_id,
            isolate_id,
            pc,
            _,
            tick,
            program_name,
            _,
            ctx,
            notify,
        ) = deser_notification(result_bytes)

        try:
            instructions = programs[program_name]
        except KeyError as error:
            libdpsl.listen_ack(ack_id, None, str(error))
            continue

        isolate = new_isolate(ctx, instructions, pc, tick)

        result = isolate.run(notify)
        events: list[Event] | None = None

        if isinstance(result[0], IsolateError):
            err, line = result
            err_msg = err.message
        else:
            events, line = result
            err_msg = ""

        events_bytes = ser_events(events if events else [])
        context_bytes = ser_ctx(ctx)

        try:
            source = sources[program_name]
        except KeyError as error:
            libdpsl.listen_ack(ack_id, None, str(error))
            continue

        try:
            txn_id = libdpsl.platform_update(
                platform_handle,
                result_bytes,
                isolate_id,
                tick,
                isolate.get_pc(),
                line,
                isolate.get_tick(),
                events_bytes,
                err_msg,
                source,
                context_bytes,
            )
        except libdpsl.PlatformShutdownError:
            continue
        except libdpsl.PlatformError as error:
            libdpsl.listen_ack(ack_id, None, str(error))
            continue

        try:
            libdpsl.listen_ack(ack_id, txn_id, "")
        except libdpsl.PlatformShutdownError:
            continue
        except libdpsl.PlatformError as error:
            libdpsl.listen_ack(ack_id, None, str(error))
            continue


def _spawn(
    name: str,
    program: str,
    args: dict[str, Any] | bytes,
    platform_handle: int,
    programs: dict[str, list[Instruction]],
    sources: dict[str, str],
    txn_id: int | None = None,
) -> tuple[int, bool]:
    alloc_id = libdpsl.platform_allocate(platform_handle)

    if isinstance(args, bytes):
        ctx = deser_ctx(args) if args else Context()
    else:
        ctx = Context(vars=args)

    instructions = programs[program]
    isolate = new_isolate(ctx, instructions, 0, 0)

    result = isolate.run(None)
    events: list[Event] | None = None

    if isinstance(result[0], IsolateError):
        err, line = result
        err_msg = err.message
    else:
        events, line = result
        err_msg = ""

    events_bytes = ser_events(events if events else [])
    context_bytes = ser_ctx(ctx)

    id_, exists = libdpsl.platform_spawn(
        platform_handle,
        isolate.get_pc(),
        line,
        isolate.get_tick(),
        events_bytes,
        err_msg,
        name,
        program,
        sources[program],
        "python",
        alloc_id,
        context_bytes,
        txn_id,
    )

    return id_, bool(exists)


def _compile(
    transpiled: list[ProgramBlock],
) -> tuple[dict[str, str], dict[str, list[Instruction]]]:
    sources: dict[str, str] = {}
    programs: dict[str, list[Instruction]] = {}

    for prog in transpiled:
        sources[prog.name] = prog.source
        programs[prog.name] = compile(prog)

    return sources, programs


SpawnFn = Callable[[str, str, dict[str, Any]], tuple[int, bool]]
GetFn = Callable[[str, str], Any]
TraceFn = Callable[[str], list[dict[str, Any]]]
ShutdownFn = Callable[[], None]


def spawn_workers(
    parallelism: int,
    platform_handle: int,
    transpiled: list[ProgramBlock],
) -> tuple[SpawnFn, GetFn, TraceFn, ShutdownFn]:
    sources, programs = _compile(transpiled)

    shutdown_event = threading.Event()

    def spawn_fn(name: str, program: str, flowargs: dict[str, Any]) -> tuple[int, bool]:
        return _spawn(name, program, flowargs, platform_handle, programs, sources)

    def spawn_child_fn(name: str, program: str, args_bytes: bytes, txn_id: int) -> None:
        _spawn(name, program, args_bytes, platform_handle, programs, sources, txn_id)

    listen_handle = libdpsl.platform_listen(platform_handle, parallelism, spawn_child_fn)

    def get_fn(name: str, var_name: str) -> Any:
        result_bytes = libdpsl.platform_get_var(platform_handle, name, var_name)
        return msgspec.msgpack.decode(result_bytes)

    def trace_fn(name: str) -> list[dict[str, Any]]:
        result_bytes = libdpsl.platform_get_trace(platform_handle, name)
        return msgspec.msgpack.decode(result_bytes)

    threads: list[threading.Thread] = []
    for _ in range(parallelism):
        t = threading.Thread(
            target=_worker,
            args=(listen_handle, platform_handle, programs, sources, shutdown_event),
            daemon=True,
        )
        t.start()
        threads.append(t)

    def shutdown_fn() -> None:
        shutdown_event.set()
        libdpsl.close_handle(listen_handle)

        for t in threads:
            t.join(timeout=5.0)

    return spawn_fn, get_fn, trace_fn, shutdown_fn


def new_postgres(
    id: int, dburl: str, addr: str, interval: int, timer_res: int, limit: int
) -> tuple[int, ShutdownFn]:
    platform_handle = libdpsl.new_postgres(id, dburl, addr, interval, timer_res, limit)

    def shutdown_fn() -> None:
        libdpsl.close_handle(platform_handle)

    return platform_handle, shutdown_fn


def spawn_inspector(platform_handle: int, addr: str) -> ShutdownFn:
    shutdown_handle = libdpsl.spawn_inspector(platform_handle, addr)

    def shutdown_fn() -> None:
        libdpsl.close_handle(shutdown_handle)

    return shutdown_fn


def _log_error(error: Any) -> None:
    logger.error("worker error: %s", error)
