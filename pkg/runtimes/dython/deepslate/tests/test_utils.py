import importlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
from typing import Any, Optional, Callable
from dataclasses import dataclass, field
from http.server import HTTPServer, BaseHTTPRequestHandler

import requests
from testcontainers.postgres import PostgresContainer

from deepslate import new_postgres, spawn_workers
from deepslate.types import Context, EventNotify
from deepslate.blocks import ProgramBlock
from deepslate.isolate import Isolate, new_isolate
from deepslate.errors import IsolateError
from deepslate.compiler import compile, Branch, Enter, Jump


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


@dataclass
class IsolateTestStep:
    notify: Optional[EventNotify] = None
    want_done: Optional[bool] = None
    want_pc: Optional[int] = None
    want_events: Optional[int] = None
    want_enter: Optional[bool] = None
    want_err: bool = False
    want_err_msg: str = ""
    want_vars: Optional[dict[str, Any]] = None


@dataclass
class IsolateTestCase:
    name: str
    prog: Any
    steps: list[IsolateTestStep]


@dataclass
class HttpRequest:
    method: str
    path: str
    body: str
    want_status: int | None = None
    want_body: str | None = None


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
    flow_name: str
    source: dict[str, str]
    steps: list[WorkerTestStep]
    want_traces: list[WantTrace]
    flowargs: dict[str, Any] = field(default_factory=dict)


def run_compiler_test(test_case: CompilerTestCase) -> None:
    got_instrs = compile(test_case.prog)

    assert len(got_instrs) == len(
        test_case.want_instrs
    ), "instruction count mismatch got %d instructions want %d" % (
        len(got_instrs),
        len(test_case.want_instrs),
    )

    for i, (got, want) in enumerate(zip(got_instrs, test_case.want_instrs)):
        got_type = type(got).__name__
        assert got_type == want.type, "instruction %d type mismatch got %r want %r" % (
            i,
            got_type,
            want.type,
        )

        if isinstance(got, Jump):
            want_loc = want.loc
            assert want_loc is not None, "instruction %d missing want.loc" % i
            assert (
                got.loc == want_loc
            ), "instruction %d jump location mismatch got %d want %d" % (
                i,
                got.loc,
                want_loc,
            )

        if isinstance(got, Branch):
            want_no = want.no
            assert want_no is not None, "instruction %d missing want.no" % i
            assert (
                got.no == want_no
            ), "instruction %d branch no mismatch got %d want %d" % (i, got.no, want_no)


def run_isolate_test(test_case: IsolateTestCase) -> None:
    instrs = compile(test_case.prog)
    ctx = Context()
    isolate = new_isolate(ctx, instrs, 0, 0)

    for i, step in enumerate(test_case.steps):
        assert_isolate_step(isolate, ctx, step, i)


def assert_isolate_step(
    isolate: Isolate,
    ctx: Any,
    step: IsolateTestStep,
    step_num: int,
) -> None:
    result = isolate.run_step(step.notify)

    if step.want_err:
        assert isinstance(result[0], IsolateError), (
            "step %d expected error got nil" % step_num
        )

        err, _ = result
        if step.want_err_msg:
            assert (
                step.want_err_msg in err.message
            ), "step %d error mismatch got %r want %r" % (
                step_num,
                err.message,
                step.want_err_msg,
            )

        return

    err_value = result[0].message if isinstance(result[0], IsolateError) else result
    assert not isinstance(result[0], IsolateError), "step %d unexpected error %r" % (
        step_num,
        err_value,
    )

    done, payload = result
    enter = payload if isinstance(payload, Enter) else None
    events = payload if isinstance(payload, list) else None

    if step.want_done is not None:
        assert done == step.want_done, "step %d done mismatch got %r want %r" % (
            step_num,
            done,
            step.want_done,
        )

    if step.want_pc is not None:
        actual_pc = isolate.get_pc()
        assert actual_pc == step.want_pc, "step %d pc mismatch got %d want %d" % (
            step_num,
            actual_pc,
            step.want_pc,
        )

    if step.want_events is not None:
        actual_events_count = len(events) if events is not None else 0
        assert (
            actual_events_count == step.want_events
        ), "step %d events count mismatch got %d want %d" % (
            step_num,
            actual_events_count,
            step.want_events,
        )

    if step.want_enter is not None:
        assert (
            enter is not None
        ) == step.want_enter, "step %d enter mismatch got %r want %r" % (
            step_num,
            enter is not None,
            step.want_enter,
        )

    if step.want_vars is not None:
        for key, want_value in step.want_vars.items():
            actual_value = ctx.get_var(key)
            assert (
                actual_value == want_value
            ), "step %d var %s mismatch got %r want %r" % (
                step_num,
                key,
                actual_value,
                want_value,
            )


def run_worker_test(
    tc: WorkerTestCase,
    platform: int,
) -> None:
    tmp_dir, pkg_name, flow_names = write_project(tc.source, tc.name)

    try:
        mypy_validate(tmp_dir, pkg_name, tc.name)

        program_blocks = load_flows(tmp_dir, pkg_name, flow_names)
        spawn_fn, get_fn, trace_fn, shutdown_fn = spawn_workers(
            2, platform, program_blocks
        )

        try:
            run_worker_test_inner(tc, spawn_fn, get_fn, trace_fn, tc.flow_name)
        finally:
            shutdown_fn()

    finally:
        shutil.rmtree(tmp_dir)


def run_worker_test_inner(
    tc: WorkerTestCase,
    spawn_fn: Any,
    get_fn: Any,
    trace_fn: Any,
    flow_name: str,
) -> None:
    isolate_name = "test-%s-%d" % (flow_name, int(time.time() * 1000))
    spawn_fn(isolate_name, flow_name, tc.flowargs)

    time.sleep(0.2)

    for step_idx, step in enumerate(tc.steps):
        if step.request is not None:
            url = "http://localhost:18767%s" % step.request.path
            resp = requests.post(
                url,
                data=step.request.body,
                headers={"Content-Type": "application/json"},
            )

            if step.request.want_status is not None:
                assert (
                    resp.status_code == step.request.want_status
                ), "step %d status code mismatch got %d want %d" % (
                    step_idx,
                    resp.status_code,
                    step.request.want_status,
                )

            if step.request.want_body is not None:
                assert (
                    resp.text == step.request.want_body
                ), "step %d response body mismatch got %s want %s" % (
                    step_idx,
                    resp.text,
                    step.request.want_body,
                )

            time.sleep(0.2)

        if step.sleep > 0:
            time.sleep(step.sleep)

        if step.want_vars is not None:
            for var_name, want_value in step.want_vars.items():
                try:
                    got_value = get_fn(isolate_name, var_name)
                except Exception:
                    got_value = None

                assert (
                    got_value == want_value
                ), "step %d var %s mismatch got %r want %r" % (
                    step_idx,
                    var_name,
                    got_value,
                    want_value,
                )

    if tc.want_traces:
        got_traces = trace_fn(isolate_name)

        assert len(got_traces) == len(
            tc.want_traces
        ), "trace count mismatch got %d want %d" % (
            len(got_traces),
            len(tc.want_traces),
        )

        for i, want_trace in enumerate(tc.want_traces):
            got_trace = got_traces[i]

            key_mismatch = (
                want_trace.key is not None and got_trace["Key"] != want_trace.key
            )
            assert not key_mismatch, "trace %d key mismatch got %r want %r" % (
                i,
                got_trace["Key"],
                want_trace.key,
            )

            assert (
                got_trace["BeforePC"] == want_trace.before_pc
            ), "trace %d before_pc mismatch got %d want %d" % (
                i,
                got_trace["BeforePC"],
                want_trace.before_pc,
            )

            assert (
                got_trace["Terminated"] == want_trace.terminated
            ), "trace %d terminated mismatch got %r want %r" % (
                i,
                got_trace["Terminated"],
                want_trace.terminated,
            )


def load_flows(
    tmp_dir: str,
    pkg_name: str,
    flow_names: list[str],
) -> list[ProgramBlock]:
    sys.path.insert(0, tmp_dir)
    pkg = importlib.import_module(pkg_name)

    return [getattr(pkg, name) for name in flow_names]


def write_project(source: dict[str, str], name: str) -> tuple[str, str, list[str]]:
    tmp_dir = tempfile.mkdtemp(prefix="dython-worker-test-")
    pkg_name = "test_%s_%d" % (name, int(time.time() * 1000))
    pkg_dir = os.path.join(tmp_dir, pkg_name)

    files, flows = collect_sources(source)
    init_content, flow_names = init_source(flows)

    os.mkdir(pkg_dir)

    for file_name, content in files:
        with open(os.path.join(pkg_dir, file_name), "w") as f:
            f.write(content)

    with open(os.path.join(pkg_dir, "__init__.py"), "w") as f:
        f.write(init_content)

    return tmp_dir, pkg_name, flow_names


def collect_sources(
    source: dict[str, str],
) -> tuple[list[tuple[str, str]], dict[str, list[str]]]:
    files: list[tuple[str, str]] = []
    flows: dict[str, list[str]] = {}

    for file_name, content in source.items():
        files.append((file_name, content))

        matches = re.findall(r"@flow\s+(?:async\s+)?def\s+(\w+)", content)
        if matches:
            flows[file_name] = matches

    return files, flows


def init_source(flows: dict[str, list[str]]) -> tuple[str, list[str]]:
    import_lines: list[str] = []
    flow_names: list[str] = []

    for file_name, func_names in flows.items():
        module_name = file_name.replace(".py", "")

        for func_name in func_names:
            import_lines.append("from .%s import %s" % (module_name, func_name))
            flow_names.append(func_name)

    call_lines = ["%s = %s()" % (name, name) for name in flow_names]

    content = "\n".join(import_lines) + "\n\n" + "\n".join(call_lines) + "\n"

    return content, flow_names


def mypy_validate(tmp_dir: str, pkg_name: str, name: str) -> None:
    result = subprocess.run(
        ["uv", "run", "python3", "-m", "mypy", "-p", pkg_name],
        capture_output=True,
        text=True,
        cwd=tmp_dir,
    )

    assert result.returncode == 0, "mypy failed for %s:\n%s\n%s" % (
        name,
        result.stdout,
        result.stderr,
    )


def setup_platform() -> tuple[int, Callable[[], None]]:
    pg = PostgresContainer("postgres:18-alpine")
    pg.start()
    time.sleep(2)

    dburl = pg.get_connection_url()
    dburl = dburl.replace("+psycopg2", "")

    if "?" in dburl:
        dburl += "&sslmode=disable"
    else:
        dburl += "?sslmode=disable"

    platform, shutdown_platform = new_postgres(1, dburl, "localhost:18767", 100, 100, 5)

    def shutdown_fn() -> None:
        shutdown_platform()
        pg.stop()

    return platform, shutdown_fn


def spawn_http_server(port: int) -> tuple[HTTPServer, Callable[[], None]]:
    class HTTPHandler(BaseHTTPRequestHandler):
        def do_GET(self) -> None:
            if self.path != "/health":
                self.send_response(404)
                self.end_headers()
                return

            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"Status": "healthy", "Code": 200}).encode())

        def do_POST(self) -> None:
            if self.path != "/echo":
                self.send_response(404)
                self.end_headers()
                return

            length = int(self.headers.get("Content-Length", 0))
            body = self.rfile.read(length)
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(body)

    server = HTTPServer(("localhost", port), HTTPHandler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()

    def shutdown_fn() -> None:
        server.shutdown()

    return server, shutdown_fn
