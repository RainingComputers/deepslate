from typing import Any, Callable
import inspect

from deepslate import libdpsl
from deepslate.blocks import ProgramBlock
from deepslate.errors import DSError


def http_listen(
    method: str,
    url: str,
) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def http_request(
    method: str,
    url: str,
    headers: dict[str, str] | None,
    data: bytes | None,
) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def sleep(duration: float) -> None:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_marshal(value: Any) -> bytes | DSError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_unmarshal[T](serialized: bytes, _type: type[T]) -> T:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def compile_flow(source: str) -> tuple[str, ProgramBlock]:
    transpiled = libdpsl.transpile(source)

    exec_ns: dict[str, Any] = {}
    exec(transpiled, exec_ns)

    for name, value in exec_ns.items():
        if callable(value):
            return name, value()

    raise ValueError("no flow function found in transpiled code")


def flow(fn: Callable) -> Callable[[], ProgramBlock]:
    source = inspect.getsource(fn)
    source = source.replace("@flow", "").lstrip()

    _, program = compile_flow(source)

    def wrapper() -> ProgramBlock:
        return program

    return wrapper  # type: ignore[return-value]
