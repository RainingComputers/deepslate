from typing import Generator

import pytest

from deepslate.tests.test_utils import (
    WorkerTestCase,
    WorkerTestStep,
    WantTrace,
    HttpRequest,
    run_worker_test,
    spawn_http_server,
    setup_platform,
)


@pytest.mark.parametrize(
    "test",
    [
        WorkerTestCase(
            name="even_odd_counter",
            flow_name="counter",
            source={
                "counter.py": """\
from deepslate import flow, http_listen, json_unmarshal


@flow
async def counter():
    even_count: int = 0
    odd_count: int = 0
    request_data: bytes
    numbers: list[int]

    while True:
        request_data = await http_listen("POST", "/numbers")

        numbers = await json_unmarshal[list[int]](request_data)

        for idx, num in enumerate(numbers):
            if num % 2 == 0:
                even_count = even_count + 1
            else:
                odd_count = odd_count + 1
"""
            },
            steps=[
                WorkerTestStep(
                    request=HttpRequest(method="POST", path="/numbers", body="[2, 4, 6]"),
                    sleep=0.2,
                    want_vars={"even_count": 3, "odd_count": 0},
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST", path="/numbers", body="[1, 3, 5, 7]"
                    ),
                    sleep=0.2,
                    want_vars={"even_count": 3, "odd_count": 4},
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST", path="/numbers", body="[10, 15, 20, 25, 30]"
                    ),
                    sleep=0.2,
                    want_vars={"even_count": 6, "odd_count": 6},
                ),
            ],
            want_traces=[
                WantTrace(before_pc=5, terminated=False, key="/numbers"),
                WantTrace(before_pc=5, terminated=False, key="/numbers"),
                WantTrace(before_pc=5, terminated=False, key="/numbers"),
            ],
        ),
        WorkerTestCase(
            name="sleep_timer",
            flow_name="sleep_test",
            source={
                "sleep_test.py": """\
from deepslate import flow, sleep


@flow
async def sleep_test():
    counter: int = 0
    counter = 1
    await sleep(1.0)
    counter = 2
    await sleep(1.0)
    counter = 3
"""
            },
            steps=[
                WorkerTestStep(sleep=0.2, want_vars={"counter": 1}),
                WorkerTestStep(sleep=1.2, want_vars={"counter": 2}),
                WorkerTestStep(sleep=1.2, want_vars={"counter": 3}),
            ],
            want_traces=[
                WantTrace(before_pc=2, terminated=False),
                WantTrace(before_pc=4, terminated=True),
            ],
        ),
        WorkerTestCase(
            name="http_request",
            flow_name="http_request_test",
            source={
                "helpers.py": """\
from dataclasses import dataclass
from deepslate import pure


@dataclass
class HealthResponse:
    Status: str
    Code: int


@pure
def get_status(resp: HealthResponse) -> str:
    return resp.Status
""",
                "http_request_test.py": """\
from deepslate import flow, http_request, json_unmarshal, DSError
from .helpers import get_status, HealthResponse


@flow
async def http_request_test():
    response_data: bytes | DSError
    resp: HealthResponse
    status: str = ""
    url: str = "http://localhost:18769/health"

    response_data = await http_request("GET", url, {}, b"")
    if not isinstance(response_data, bytes):
        return response_data

    resp = await json_unmarshal[HealthResponse](response_data)
    status = get_status(resp)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=0.5,
                    want_vars={
                        "status": "healthy",
                    },
                ),
            ],
            want_traces=[
                WantTrace(
                    before_pc=4, terminated=True, key="http://localhost:18769/health"
                ),
            ],
        ),
        WorkerTestCase(
            name="impure_http_request",
            flow_name="impure_http_request_test",
            source={
                "helpers.py": """\
from deepslate import impure
import urllib.request
import json


@impure
def get_health_status(url: str) -> str:
    with urllib.request.urlopen(url) as resp:
        data = json.loads(resp.read().decode())
        return data["Status"]
""",
                "impure_http_request_test.py": """\
from deepslate import flow
from .helpers import get_health_status


@flow
async def impure_http_request_test():
    status: str = ""
    status = await get_health_status("http://localhost:18769/health")
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=0.5,
                    want_vars={
                        "status": "healthy",
                    },
                ),
            ],
            want_traces=[
                WantTrace(
                    before_pc=1,
                    terminated=True,
                ),
            ],
        ),
        WorkerTestCase(
            name="http_request_body",
            flow_name="echo_request_test",
            source={
                "echo_request_test.py": """\
from deepslate import flow, http_request, json_marshal, json_unmarshal, DSError


@flow
async def echo_request_test():
    body: bytes | DSError
    response_data: bytes | DSError
    value: int = 0
    url: str = "http://localhost:18769/echo"

    body = await json_marshal(42)
    if not isinstance(body, bytes):
        return body

    response_data = await http_request("POST", url, {}, body)
    if not isinstance(response_data, bytes):
        return response_data

    value = await json_unmarshal[int](response_data)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=0.5,
                    want_vars={"value": 42},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="flow_with_args",
            flow_name="add",
            source={
                "add.py": """\
from deepslate import flow


@flow
async def add(a: int, b: int):
    res: int = a + b
""",
            },
            flowargs={"a": 3, "b": 5},
            steps=[WorkerTestStep(sleep=0.2, want_vars={"res": 8})],
            want_traces=[],
        ),
        WorkerTestCase(
            name="impure_void",
            flow_name="impure_void_test",
            source={
                "helpers.py": """\
from deepslate import impure


@impure
def noop() -> None:
    pass
""",
                "impure_void_test.py": """\
from deepslate import flow
from .helpers import noop


@flow
async def impure_void_test():
    x: int = 1
    await noop()
    x = 2
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=0.2,
                    want_vars={
                        "x": 2,
                    },
                ),
            ],
            want_traces=[
                WantTrace(
                    before_pc=1,
                    terminated=True,
                ),
            ],
        ),
        WorkerTestCase(
            name="http_listen_excl_last_write_wins",
            flow_name="double_write_excl",
            source={
                "double_write_excl.py": """\
from deepslate import flow, http_listen_excl, writer
from deepslate import HttpListenExclHandle


@flow
async def double_write_excl():
    handle: HttpListenExclHandle

    while True:
        handle = await http_listen_excl("POST", "/double_write_excl")

        w = writer(handle)

        w(200, b"first")
        w(201, b"second")
"""
            },
            steps=[
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/double_write_excl",
                        body="ping",
                        want_status=201,
                        want_body="second",
                    ),
                    sleep=0.2,
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="http_listen_excl_write_resp",
            flow_name="echo_excl",
            source={
                "echo_excl.py": """\
from deepslate import flow, http_listen_excl, body, writer
from deepslate import HttpListenExclHandle


@flow
async def echo_excl():
    count: int = 0
    handle: HttpListenExclHandle

    while True:
        handle = await http_listen_excl("POST", "/echo_excl")

        count = count + 1

        w = writer(handle)
        data = body(handle)

        w(201, data)
"""
            },
            steps=[
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/echo_excl",
                        body="hello",
                        want_status=201,
                        want_body="hello",
                    ),
                    sleep=0.2,
                    want_vars={"count": 1},
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/echo_excl",
                        body="world",
                        want_status=201,
                        want_body="world",
                    ),
                    sleep=0.2,
                    want_vars={"count": 2},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="http_listen_with_timeout_expires",
            flow_name="py_timeout_main",
            source={
                "py_timeout_main.py": """\
from deepslate import flow, http_listen_with_timeout, DSError


@flow
async def py_timeout_main() -> None:
    timed_out: int = 0
    data: bytes | DSError
    data = await http_listen_with_timeout("POST", "/py_timeout_never", 1.0)
    if not isinstance(data, bytes):
        timed_out = 1
""",
            },
            steps=[
                WorkerTestStep(sleep=2.0, want_vars={"timed_out": 1}),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="http_listen_with_timeout_success",
            flow_name="py_timeout_success",
            source={
                "py_timeout_success.py": """\
from deepslate import flow, http_listen_with_timeout, DSError


@flow
async def py_timeout_success() -> None:
    got: int = 0
    data: bytes | DSError
    data = await http_listen_with_timeout("POST", "/py_timeout_ok", 60.0)
    if isinstance(data, bytes):
        got = 1
"""
            },
            steps=[
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/py_timeout_ok",
                        body="hi",
                        want_status=200,
                    ),
                ),
                WorkerTestStep(sleep=1.0, want_vars={"got": 1}),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="http_listen_excl_with_timeout_success",
            flow_name="py_timeout_excl_ok",
            source={
                "py_timeout_excl_ok.py": """\
from deepslate import flow, http_listen_excl_with_timeout
from deepslate import DSError, HttpListenExclHandle, body, writer


@flow
async def py_timeout_excl_ok() -> None:
    handle: HttpListenExclHandle | DSError
    handle = await http_listen_excl_with_timeout("POST", "/py_timeout_excl_ok", 60.0)
    if isinstance(handle, HttpListenExclHandle):
        w = writer(handle)
        data = body(handle)
        w(201, data)
"""
            },
            steps=[
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/py_timeout_excl_ok",
                        body="hello",
                        want_status=201,
                        want_body="hello",
                    ),
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="http_listen_excl_with_timeout_expires",
            flow_name="py_timeout_excl_main",
            source={
                "py_timeout_excl_main.py": """\
from deepslate import flow, http_listen_excl_with_timeout
from deepslate import DSError, HttpListenExclHandle


@flow
async def py_timeout_excl_main() -> None:
    timed_out: int = 0
    handle: HttpListenExclHandle | DSError
    handle = await http_listen_excl_with_timeout(
        "POST", "/py_timeout_excl_never", 1.0
    )
    if not isinstance(handle, HttpListenExclHandle):
        timed_out = 1
""",
            },
            steps=[
                WorkerTestStep(sleep=2.0, want_vars={"timed_out": 1}),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="sub_program_spawn",
            flow_name="parent_flow",
            source={
                "child_flow.py": """\
from deepslate import flow, http_listen, DSError


@flow
async def child_flow():
    request_data: bytes
    request_data = await http_listen("POST", "/child")
""",
                "parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .child_flow import child_flow


@flow
async def parent_flow():
    x: int = 10
    dpslio.create_task(child_flow())
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=2.0,
                    want_vars={"x": 10},
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST", path="/child", body="{}", want_status=200
                    ),
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="waitgroup",
            flow_name="wg_parent_flow",
            source={
                "child_wg_flow_a.py": """\
from deepslate import dpslio
from deepslate import flow, http_listen, DSError


@flow
async def child_wg_flow_a(wg: dpslio.WaitGroup):
    request_data: bytes
    request_data = await http_listen("POST", "/child_wg_a")
    await wg.done()
""",
                "child_wg_flow_b.py": """\
from deepslate import dpslio
from deepslate import flow, http_listen, DSError


@flow
async def child_wg_flow_b(wg: dpslio.WaitGroup):
    request_data: bytes
    request_data = await http_listen("POST", "/child_wg_b")
    await wg.done()
""",
                "wg_parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .child_wg_flow_a import child_wg_flow_a
from .child_wg_flow_b import child_wg_flow_b


@flow
async def wg_parent_flow() -> None:
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(2)
    dpslio.create_task(child_wg_flow_a(wg))
    dpslio.create_task(child_wg_flow_b(wg))
    await wg.wait()
    completed: int = 1
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"completed": None},
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/child_wg_a",
                        body="{}",
                        want_status=200,
                    ),
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST",
                        path="/child_wg_b",
                        body="{}",
                        want_status=200,
                    ),
                ),
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"completed": 1},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="channel",
            flow_name="chan_parent_flow",
            source={
                "helpers.py": """\
from deepslate import impure


@impure
def format_route(value: int) -> str:
    return f"/get/{value}"
""",
                "child_chan_flow.py": """\
from deepslate import dpslio
from deepslate import flow, http_listen, DSError
from .helpers import format_route


@flow
async def child_chan_flow(ch: dpslio.Queue[int], wg: dpslio.WaitGroup):
    value: int = await ch.get()
    route: str = await format_route(value)
    request_data: bytes
    request_data = await http_listen("GET", route)
    await wg.done()
""",
                "chan_parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .child_chan_flow import child_chan_flow


@flow
async def chan_parent_flow() -> None:
    ch: dpslio.Queue[int] = dpslio.Queue[int]()
    await ch.put(1)
    await ch.put(2)
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(2)
    dpslio.create_task(child_chan_flow(ch, wg))
    dpslio.create_task(child_chan_flow(ch, wg))
    await wg.wait()
    completed: int = 1
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="GET",
                        path="/get/1",
                        body="",
                        want_status=200,
                    ),
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="GET",
                        path="/get/2",
                        body="",
                        want_status=200,
                    ),
                ),
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"completed": 1},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="channel_result_type",
            flow_name="chan_result_flow",
            source={
                "chan_result_flow.py": """\
from deepslate import dpslio
from deepslate import flow, json_unmarshal, DSError


@flow
async def chan_result_flow() -> None:
    ch: dpslio.Queue[int | DSError] = dpslio.Queue[int | DSError]()
    ok_value: int | DSError = 42
    err_value: int | DSError = await json_unmarshal[int](b"not-an-int")
    await ch.put(ok_value)
    await ch.put(err_value)
    first: int | DSError = await ch.get()
    second: int | DSError = await ch.get()
    ok_result: int = 0
    err_result: int = 0
    if isinstance(first, int):
        ok_result = first
    if not isinstance(second, int):
        err_result = 1
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=2.0,
                    want_vars={"ok_result": 42, "err_result": 1},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="select",
            flow_name="select_parent_flow",
            source={
                "sel_child_flow.py": """\
from deepslate import dpslio
from deepslate import flow, sleep


@flow
async def sel_child_flow(ch: dpslio.Queue[int], v: int, d: float, wg: dpslio.WaitGroup):
    await sleep(d)
    await ch.put(v)
    await wg.done()
""",
                "select_parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .sel_child_flow import sel_child_flow


@flow
async def select_parent_flow() -> None:
    ch1: dpslio.Queue[int] = dpslio.Queue[int]()
    ch2: dpslio.Queue[int] = dpslio.Queue[int]()
    result: int = 0
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(2)
    dpslio.create_task(sel_child_flow(ch1, 1, 0.5, wg))
    dpslio.create_task(sel_child_flow(ch2, 2, 5.0, wg))
    match dpslio.select:
        case _ if v := await ch1.get():
            result = v
        case _ if v := await ch2.get():
            result = v
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"result": 1},
                ),
                WorkerTestStep(
                    sleep=5.0,
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="mutex",
            flow_name="mutex_parent_flow",
            source={
                "child_mutex_flow.py": """\
from deepslate import dpslio
from deepslate import flow, http_listen, DSError


@flow
async def child_mutex_flow(mu: dpslio.Lock, ch: dpslio.Queue[int]):
    await mu.acquire()
    request_data: bytes
    request_data = await http_listen("POST", "/mutex_child")
    await ch.put(1)
    await mu.release()
""",
                "mutex_parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .child_mutex_flow import child_mutex_flow


@flow
async def mutex_parent_flow() -> None:
    mu: dpslio.Lock = dpslio.Lock()
    ch: dpslio.Queue[int] = dpslio.Queue[int]()
    dpslio.create_task(child_mutex_flow(mu, ch))
    dpslio.create_task(child_mutex_flow(mu, ch))
    r1: int = await ch.get()
    r2: int = await ch.get()
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST", path="/mutex_child", body="{}", want_status=200
                    ),
                ),
                WorkerTestStep(
                    sleep=3.0,
                ),
                WorkerTestStep(
                    request=HttpRequest(
                        method="POST", path="/mutex_child", body="{}", want_status=200
                    ),
                ),
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"r1": 1, "r2": 1},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="flow_function_call",
            flow_name="caller_flow",
            source={
                "adder.py": """\
from deepslate import flow


@flow
async def adder(a: int, b: int) -> int:
    result: int = a + b
    return result
""",
                "caller_flow.py": """\
from deepslate import flow
from .adder import adder


@flow
async def caller_flow():
    sum_val: int = await adder(3, 5)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"sum_val": 8},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="call_var_shadowing",
            flow_name="shadow_caller_flow",
            source={
                "shadow_inner.py": """\
from deepslate import flow, sleep


@flow
async def shadow_inner(seed: int) -> int:
    shared: int = 99
    await sleep(3.0)
    return shared + seed
""",
                "shadow_caller_flow.py": """\
from deepslate import flow
from .shadow_inner import shadow_inner


@flow
async def shadow_caller_flow():
    shared: int = 1
    total: int = await shadow_inner(1)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=2.0,
                    want_vars={"shared": 99},
                ),
                WorkerTestStep(
                    sleep=4.0,
                    want_vars={"shared": 1, "total": 100},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="callee_error_halts_caller",
            flow_name="err_caller_flow",
            source={
                "err_inner.py": """\
from deepslate import flow


@flow
async def err_inner(a: int) -> int:
    zero: int = 0
    return a % zero
""",
                "err_caller_flow.py": """\
from deepslate import flow
from .err_inner import err_inner


@flow
async def err_caller_flow():
    reached: int = 0
    value: int = await err_inner(1)
    reached = 1
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"reached": 0},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="flow_function_call_no_return",
            flow_name="caller_flow",
            source={
                "noop.py": """\
from deepslate import flow, sleep


@flow
async def noop(a: int, b: int) -> None:
    result: int = a + b
    await sleep(1.0)
""",
                "caller_flow.py": """\
from deepslate import flow
from .noop import noop


@flow
async def caller_flow():
    finished: int = 0
    await noop(3, 5)
    finished = 1
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"finished": 1},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="select_default",
            flow_name="select_default_flow",
            source={
                "select_default_flow.py": """\
from deepslate import dpslio
from deepslate import flow


@flow
async def select_default_flow() -> None:
    ch: dpslio.Queue[int] = dpslio.Queue[int]()
    result: int = 0
    match dpslio.select:
        case _ if v := await ch.get():
            result = v
        case _:
            result = 99
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=2.0,
                    want_vars={"result": 99},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="select_second",
            flow_name="select_second_parent_flow",
            source={
                "sel_child_flow.py": """\
from deepslate import dpslio
from deepslate import flow, sleep


@flow
async def sel_child_flow(ch: dpslio.Queue[int], v: int, d: float, wg: dpslio.WaitGroup):
    await sleep(d)
    await ch.put(v)
    await wg.done()
""",
                "select_second_parent_flow.py": """\
from deepslate import dpslio
from deepslate import flow
from .sel_child_flow import sel_child_flow


@flow
async def select_second_parent_flow() -> None:
    ch1: dpslio.Queue[int] = dpslio.Queue[int]()
    ch2: dpslio.Queue[int] = dpslio.Queue[int]()
    result: int = 0
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(2)
    dpslio.create_task(sel_child_flow(ch1, 11, 5.0, wg))
    dpslio.create_task(sel_child_flow(ch2, 22, 0.5, wg))
    match dpslio.select:
        case _ if v := await ch1.get():
            result = v
        case _ if v := await ch2.get():
            result = v
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=3.0,
                    want_vars={"result": 22},
                ),
                WorkerTestStep(
                    sleep=5.0,
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="child_flow_join_suspend",
            flow_name="join_caller",
            source={
                "suspend_child.py": """\
from deepslate import flow, http_request, sleep, DSError


@flow
async def suspend_child(url: str) -> bytes:
    resp: bytes | DSError = b""
    while True:
        resp = await http_request("GET", url, {}, b"")
        if isinstance(resp, bytes):
            return resp
        await sleep(2.0)
""",
                "join_caller.py": """\
from deepslate import flow
from .suspend_child import suspend_child


@flow
async def join_caller() -> None:
    url: str = "http://localhost:18769/health"
    raw: bytes = await suspend_child(url)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=2.0,
                    want_vars={"raw": b'{"Status": "healthy", "Code": 200}'},
                ),
            ],
            want_traces=[],
        ),
        WorkerTestCase(
            name="nested_call_stack_suspend",
            flow_name="stack_caller_flow",
            source={
                "stack_inner.py": """\
from deepslate import flow, sleep


@flow
async def stack_inner(a: int) -> int:
    await sleep(4.0)
    return a + 1
""",
                "stack_outer.py": """\
from deepslate import flow
from .stack_inner import stack_inner


@flow
async def stack_outer(a: int) -> int:
    inner: int = await stack_inner(a)
    return inner + 1
""",
                "stack_caller_flow.py": """\
from deepslate import flow
from .stack_outer import stack_outer


@flow
async def stack_caller_flow():
    value: int = await stack_outer(1)
""",
            },
            steps=[
                WorkerTestStep(
                    sleep=6.0,
                    want_vars={"value": 3},
                ),
            ],
            want_traces=[],
        ),
    ],
    ids=lambda t: t.name,
)
def test_worker(platform: int, test: WorkerTestCase) -> None:
    platform_handle = platform
    run_worker_test(test, platform_handle)


@pytest.fixture(scope="module")
def platform() -> Generator[int, None, None]:
    platform_handle, shutdown_platform = setup_platform()
    http_server, shutdown_http_server = spawn_http_server(18769)

    yield platform_handle

    shutdown_platform()
    shutdown_http_server()
