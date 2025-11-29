import json
import subprocess
import tempfile
import threading
import time
from dataclasses import dataclass
from http.server import HTTPServer, BaseHTTPRequestHandler
from typing import Any, Optional

import requests as http_requests
from testcontainers.postgres import PostgresContainer  # type: ignore[import-untyped]

from deepslate import libdpsl
from deepslate.platform import Context, EventNotify
from deepslate.isolate import Isolate, new_isolate
from deepslate.errors import IsolateError
from deepslate.compiler import compile, Branch, Jump
from deepslate.worker import spawn_workers
from deepslate.stdlib import compile_flow


@dataclass
class WantInstruction:
    type: str
    no: Optional[int] = None
    loc: Optional[int] = None
    start_len: Optional[int] = None
    trigger_len: Optional[int] = None


@dataclass
class CompilerTestCase:
    name: str
    prog: Any
    want_instrs: list[WantInstruction]


def run_compiler_test(test_case: CompilerTestCase) -> None:
    got_instrs = compile(test_case.prog)

    assert len(got_instrs) == len(
        test_case.want_instrs
    ), f"got {len(got_instrs)} instructions want {len(test_case.want_instrs)}"

    for i, (got, want) in enumerate(zip(got_instrs, test_case.want_instrs)):
        got_type = type(got).__name__

        assert (
            got_type == want.type
        ), f"instruction {i} type mismatch got {got_type!r} want {want.type!r}"

        if isinstance(got, Jump):
            assert got.loc == want.loc, (
                f"instruction {i} jump location mismatch "
                f"got {got.loc} want {want.loc}"
            )

        if isinstance(got, Branch):
            assert (
                got.no == want.no
            ), f"instruction {i} branch no mismatch got {got.no} want {want.no}"


@dataclass
class IsolateTestStep:
    notify: Optional[EventNotify] = None
    want_done: Optional[bool] = None
    want_pc: Optional[int] = None
    want_events: Optional[int] = None
    want_err: bool = False
    want_err_msg: str = ""
    want_vars: Optional[dict[str, Any]] = None


def assert_isolate_step(
    iso: Isolate,
    ctx: Any,
    step: IsolateTestStep,
    step_num: int,
) -> None:
    result = iso.run_step(step.notify)

    if step.want_err:
        assert isinstance(
            result[0], IsolateError
        ), f"step {step_num} expected error got nil"
        err, _ = result
        if step.want_err_msg:
            assert step.want_err_msg in err.message, (
                f"step {step_num} error message mismatch "
                f"got {err.message!r} want {step.want_err_msg!r}"
            )
        return

    err_value = result[0].message if isinstance(result[0], IsolateError) else result
    err_msg = f"step {step_num} unexpected error {err_value!r}"
    assert not isinstance(result[0], IsolateError), err_msg

    done, events = result

    if step.want_done is not None:
        assert (
            done == step.want_done
        ), f"step {step_num} done mismatch got {done} want {step.want_done}"

    if step.want_pc is not None:
        actual_pc = iso.get_pc()
        assert (
            actual_pc == step.want_pc
        ), f"step {step_num} pc mismatch got {actual_pc} want {step.want_pc}"

    if step.want_events is not None:
        actual_events_count = len(events) if events is not None else 0
        assert actual_events_count == step.want_events, (
            f"step {step_num} events count mismatch "
            f"got {actual_events_count} want {step.want_events}"
        )

    if step.want_vars is not None:
        for key, want_value in step.want_vars.items():
            actual_value = ctx.get_var(key)
            assert actual_value == want_value, (
                f"step {step_num} var {key} mismatch "
                f"got {actual_value!r} want {want_value!r}"
            )


def assert_isolate_steps(
    prog: Any,
    steps: list[IsolateTestStep],
) -> None:
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    for i, step in enumerate(steps):
        assert_isolate_step(iso, ctx, step, i)


@dataclass
class IsolateTestCase:
    name: str
    prog: Any
    steps: list[IsolateTestStep]


def run_isolate_test(test_case: IsolateTestCase) -> None:
    assert_isolate_steps(test_case.prog, test_case.steps)


def new_test_context() -> Context:
    return Context()


def spawn_health_server(port: int) -> tuple[HTTPServer, threading.Thread]:
    class HealthHandler(BaseHTTPRequestHandler):
        def do_GET(self) -> None:
            if self.path == "/health":
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(json.dumps("healthy").encode())
            else:
                self.send_response(404)
                self.end_headers()

        def log_message(self, format: str, *args: Any) -> None:
            pass

    server = HTTPServer(("localhost", port), HealthHandler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()

    return server, thread


def shutdown_health_server(server: HTTPServer) -> None:
    server.shutdown()


@dataclass
class HttpRequest:
    method: str
    path: str
    body: str


@dataclass
class WorkerTestStep:
    request: Optional[HttpRequest] = None
    sleep: float = 0.0
    want_vars: Optional[dict[str, Any]] = None


@dataclass
class WantTrace:
    before_pc: int
    terminated: bool
    key: str | None = None


@dataclass
class WorkerTestCase:
    name: str
    source: str
    steps: list[WorkerTestStep]
    want_traces: list[WantTrace]


def mypy_validate(source: str, name: str) -> None:
    transpiled = libdpsl.transpile(source)

    with tempfile.NamedTemporaryFile(mode="w", suffix=".py", delete=False) as f:
        f.write(transpiled)
        f.flush()
        result = subprocess.run(
            ["uv", "run", "python3", "-m", "mypy", f.name],
            capture_output=True,
            text=True,
        )

        assert (
            result.returncode == 0
        ), f"mypy failed for {name}:\n{result.stdout}\n{result.stderr}"


def run_worker_test(
    tc: WorkerTestCase,
    platform_handle: int,
) -> None:
    mypy_validate(tc.source, tc.name)

    program_name, program = compile_flow(tc.source)
    programs = {program_name: program}

    create_fn, get_fn, trace_fn, shutdown_fn = spawn_workers(2, platform_handle, programs)

    try:
        isolate_name = f"test-{program_name}-{int(time.time() * 1000)}"
        create_fn(isolate_name, program_name)

        time.sleep(0.2)

        for step_idx, step in enumerate(tc.steps):
            if step.request is not None:
                url = f"http://localhost:18768{step.request.path}"
                http_requests.post(
                    url,
                    data=step.request.body,
                    headers={"Content-Type": "application/json"},
                )
                time.sleep(0.2)

            if step.sleep > 0:
                time.sleep(step.sleep)

            if step.want_vars is not None:
                for var_name, want_value in step.want_vars.items():
                    got_value = get_fn(isolate_name, var_name)
                    assert got_value == want_value, (
                        f"step {step_idx} var {var_name} mismatch "
                        f"got {got_value!r} want {want_value!r}"
                    )

        if tc.want_traces:
            got_traces = trace_fn(isolate_name)

            assert len(got_traces) == len(tc.want_traces), (
                f"trace count mismatch got {len(got_traces)} "
                f"want {len(tc.want_traces)}"
            )

            for i, want_trace in enumerate(tc.want_traces):
                got_trace = got_traces[i]
                key_mismatch = (
                    want_trace.key is not None and got_trace["Key"] != want_trace.key
                )

                assert not key_mismatch, (
                    f"trace {i} key mismatch got {got_trace['Key']!r} "
                    f"want {want_trace.key!r}"
                )
                assert got_trace["BeforePC"] == want_trace.before_pc, (
                    f"trace {i} before_pc mismatch got {got_trace['BeforePC']} "
                    f"want {want_trace.before_pc}"
                )
                assert got_trace["Terminated"] == want_trace.terminated, (
                    f"trace {i} terminated mismatch got {got_trace['Terminated']} "
                    f"want {want_trace.terminated}"
                )
    finally:
        shutdown_fn()


def setup_platform() -> tuple[int, PostgresContainer]:
    pg = PostgresContainer("postgres:18-alpine")
    pg.start()
    time.sleep(2)

    dburl = pg.get_connection_url()
    dburl = dburl.replace("+psycopg2", "")

    if "?" in dburl:
        dburl += "&sslmode=disable"
    else:
        dburl += "?sslmode=disable"

    handle = libdpsl.new_postgres(1, dburl, "localhost:18768", 100, 100, 5)

    return handle, pg


def teardown_platform(pg: PostgresContainer) -> None:
    pg.stop()
