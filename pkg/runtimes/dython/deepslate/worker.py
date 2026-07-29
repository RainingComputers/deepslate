from typing import Callable, Any
import logging
import threading

from deepslate import libdpsl
from deepslate.blocks import ProgramBlock
from deepslate.serde import msgpack_decode
from deepslate.types import (
    Context,
    Event,
    EventNotify,
    ser_ctx_list,
    ser_events,
    ser_int_list,
    ser_str_list,
    deser_ctx,
    deser_notification,
)
from deepslate.compiler import compile, Enter, Instruction
from deepslate.isolate import Isolate, new_isolate
from deepslate.errors import IsolateError

logger = logging.getLogger(__name__)


_Stack = tuple[list[int], list[int], list[int], list[str], list[str], list[Context]]


def _new_isolates(
    pc: list[int],
    tick: list[int],
    program: list[str],
    ctx: list[Context],
    programs: dict[str, list[Instruction]],
) -> list[Isolate]:
    return [
        new_isolate(ctx[i], programs[program[i]], pc[i], tick[i])
        for i in range(len(program))
    ]


def _destructure_isolates(
    isolates: list[Isolate],
    program: list[str],
    sources: dict[str, str],
) -> _Stack:
    pc = [isolate.get_pc() for isolate in isolates]
    line = [isolate.get_line() for isolate in isolates]
    tick = [isolate.get_tick() for isolate in isolates]
    ctx = [isolate.get_context() for isolate in isolates]
    source = [sources.get(name, "") for name in program]

    return pc, line, tick, program, source, ctx


def _callee_context(args: dict[str, object]) -> Context:
    return Context(vars=dict(args))


def _run_isolate(
    isolates: list[Isolate],
    notify: EventNotify | None,
) -> tuple[list[Event] | None, Enter | None, str]:
    payload, _ = isolates[-1].run(notify)

    if isinstance(payload, IsolateError):
        return None, None, payload.message

    if isinstance(payload, Enter):
        return None, payload, ""

    return payload, None, ""


def _run_stack(
    pc: list[int],
    tick: list[int],
    program: list[str],
    ctx: list[Context],
    notify: EventNotify | None,
    programs: dict[str, list[Instruction]],
    sources: dict[str, str],
    max_stack_depth: int,
) -> tuple[_Stack, list[Event] | None, str]:
    program = list(program)

    isolates = _new_isolates(pc, tick, program, ctx, programs)

    def run_top(
        notify: EventNotify | None,
    ) -> tuple[bool, list[Event] | None, str]:
        top = len(isolates) - 1

        events, enter, err_msg = _run_isolate(isolates, notify)
        if err_msg or (events is not None and len(events) > 0):
            return True, events, err_msg

        if enter is None:
            if len(isolates) == 1:
                return True, None, ""

            callee_ctx = isolates[top].get_context()
            del isolates[top:]
            del program[top:]

            err = isolates[-1].callee_notify(callee_ctx)
            if err is not None:
                return True, None, err.message

            return False, None, ""

        if len(isolates) >= max_stack_depth:
            return (
                True,
                None,
                f"call stack deeper than {max_stack_depth} frames",
            )

        if enter.program not in programs:
            return True, None, f"unknown program {enter.program}"

        callee_ctx = _callee_context(enter.args(isolates[top].get_context()))

        isolates.append(new_isolate(callee_ctx, programs[enter.program], 0, 0))
        program.append(enter.program)

        return False, None, ""

    while True:
        stop, events, err_msg = run_top(notify)
        notify = None

        if stop:
            return (
                _destructure_isolates(isolates, program, sources),
                events,
                err_msg,
            )


def _worker(
    listen_handle: int,
    platform_handle: int,
    programs: dict[str, list[Instruction]],
    sources: dict[str, str],
    max_stack_depth: int,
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
            _,
            pc,
            _,
            tick,
            program,
            ctx,
            notify,
        ) = deser_notification(result_bytes)

        try:
            stack, events, err_msg = _run_stack(
                pc, tick, program, ctx, notify, programs, sources, max_stack_depth
            )
        except KeyError as error:
            libdpsl.listen_ack(ack_id, None, str(error))
            continue

        out_pc, out_line, out_tick, out_program, out_source, out_ctx = stack
        events_bytes = ser_events(events if events else [])

        try:
            txn_id = libdpsl.platform_update(
                platform_handle,
                result_bytes,
                isolate_id,
                ser_int_list(out_pc),
                ser_int_list(out_line),
                ser_int_list(out_tick),
                ser_str_list(out_program),
                ser_str_list(out_source),
                ser_ctx_list(out_ctx),
                events_bytes,
                err_msg,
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
    max_stack_depth: int,
    txn_id: int | None = None,
) -> tuple[int, bool]:
    alloc_id = libdpsl.platform_allocate(platform_handle)

    if isinstance(args, bytes):
        ctx = deser_ctx(args)
    else:
        ctx = Context(vars=args)

    stack, events, err_msg = _run_stack(
        [0], [0], [program], [ctx], None, programs, sources, max_stack_depth
    )

    out_pc, out_line, out_tick, out_program, out_source, out_ctx = stack
    events_bytes = ser_events(events if events else [])

    id_, exists = libdpsl.platform_spawn(
        platform_handle,
        ser_int_list(out_pc),
        ser_int_list(out_line),
        ser_int_list(out_tick),
        ser_str_list(out_program),
        ser_str_list(out_source),
        ser_ctx_list(out_ctx),
        events_bytes,
        err_msg,
        name,
        "python",
        alloc_id,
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
    max_stack_depth = libdpsl.platform_max_stack_depth(platform_handle)

    def spawn_fn(name: str, program: str, flowargs: dict[str, Any]) -> tuple[int, bool]:
        return _spawn(
            name,
            program,
            flowargs,
            platform_handle,
            programs,
            sources,
            max_stack_depth,
        )

    def spawn_child_fn(name: str, program: str, args_bytes: bytes, txn_id: int) -> None:
        _spawn(
            name,
            program,
            args_bytes,
            platform_handle,
            programs,
            sources,
            max_stack_depth,
            txn_id,
        )

    def get_fn(name: str, var_name: str) -> Any:
        result_bytes = libdpsl.platform_get_var(platform_handle, name, var_name)
        return msgpack_decode(result_bytes)

    def trace_fn(name: str) -> list[dict[str, Any]]:
        result_bytes = libdpsl.platform_get_trace(platform_handle, name)
        return msgpack_decode(result_bytes)

    listen_handle = libdpsl.platform_listen(platform_handle, parallelism, spawn_child_fn)

    shutdown_event = threading.Event()
    threads: list[threading.Thread] = []
    for _ in range(parallelism):
        t = threading.Thread(
            target=_worker,
            args=(
                listen_handle,
                platform_handle,
                programs,
                sources,
                max_stack_depth,
                shutdown_event,
            ),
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
