from typing import Generator

import pytest

from deepslate.tests.test_utils import (
    WorkerTestCase,
    WorkerTestStep,
    WantTrace,
    HttpRequest,
    run_worker_test,
    spawn_http_server,
    shutdown_http_server,
    setup_platform,
    teardown_platform,
)


@pytest.mark.parametrize(
    "test",
    [
        WorkerTestCase(
            name="even_odd_counter",
            flow_name="counter",
            source={
                "counter.py": """\
from deepslate.prelude import *
from deepslate.transpile import flow


@flow
async def counter():
    even_count: int = 0
    odd_count: int = 0
    request_data: bytes | DSError
    numbers: list[int]

    while True:
        request_data = http_listen("POST", "/numbers")
        if not isinstance(request_data, bytes):
            return request_data

        numbers = json_unmarshal[list[int]](request_data)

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
from deepslate.prelude import *
from deepslate.transpile import flow


@flow
async def sleep_test():
    counter: int = 0
    counter = 1
    sleep(1.0)
    counter = 2
    sleep(1.0)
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
from deepslate.imports import pure


@pure
def get_status(resp: dict[str, str]) -> str:
    return resp["Status"]
""",
                "http_request_test.py": """\
from deepslate.prelude import *
from deepslate.transpile import flow
from .helpers import get_status


@flow
async def http_request_test():
    response_data: bytes | DSError
    resp: dict[str, str]
    status: str = ""
    url: str = "http://localhost:18769/health"

    response_data = http_request("GET", url, {}, b"")
    if not isinstance(response_data, bytes):
        return response_data

    resp = json_unmarshal[dict[str, str]](response_data)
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
    ],
    ids=lambda t: t.name,
)
def test_worker(platform: int, test: WorkerTestCase) -> None:
    run_worker_test(test, platform)


@pytest.fixture(scope="module")
def platform() -> Generator[int, None, None]:
    platform_handle, postgres = setup_platform()
    http_server, _ = spawn_http_server(18769)

    yield platform_handle

    shutdown_http_server(http_server)
    teardown_platform(postgres)
