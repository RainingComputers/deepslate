# flake8: noqa: E302

from typing import Callable

class PlatformError(Exception):
    pass

class PlatformShutdownError(PlatformError):
    pass

def transpile(source: str, import_metadata: Callable[[str], bytes]) -> str: ...
def new_postgres(
    id: int,
    dburl: str,
    addr: str,
    interval: int,
    timer_res: int,
    limit: int,
) -> int: ...
def spawn_inspector(platform_handle: int, addr: str) -> int: ...
def platform_listen(
    platform_handle: int,
    parallelism: int,
    spawn_child_fn: Callable[[str, str, bytes, int], None],
) -> int: ...
def platform_allocate(platform_handle: int) -> int: ...
def platform_spawn(
    platform_handle: int,
    pc: int,
    line: int,
    tick: int,
    events: bytes,
    err_msg: str,
    name: str,
    program: str,
    source: str,
    lang: str,
    alloc_id: int,
    context: bytes,
    txn_id: int | None,
) -> tuple[int, int]: ...
def platform_update(
    platform_handle: int,
    notification_bytes: bytes,
    isolate_id: int,
    curr_tick: int,
    pc: int,
    line: int,
    next_tick: int,
    events: bytes,
    err_msg: str,
    source: str,
    context: bytes,
) -> int: ...
def platform_get_var(
    platform_handle: int,
    name: str,
    var_name: str,
) -> bytes: ...
def platform_get_trace(platform_handle: int, name: str) -> bytes: ...
def listen_recv(listen_handle: int) -> bytes: ...
def listen_ack(ack_id: int, txn_id: int | None, err_msg: str) -> None: ...
def listen_write(write_id: int, status: int, data: bytes) -> None: ...
def close_handle(handle: int) -> None: ...
