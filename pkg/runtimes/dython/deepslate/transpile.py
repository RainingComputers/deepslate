import inspect
import sys
from types import ModuleType
from typing import Any, Callable

from deepslate import libdpsl
from deepslate.blocks import ProgramBlock
from deepslate.imports import import_metadata, mark_program
from deepslate.types import ser_func_metadata_optional


def flow(func: Callable) -> Callable[..., Any]:
    module = sys.modules[func.__module__]

    source = inspect.getsource(func)
    source = source.replace("@flow", "").lstrip()

    func_name = func.__name__

    _, program_block = transpile_flow(source, func_name, module)

    def wrapper() -> Any:
        return program_block

    return mark_program(func, wrapper)


def transpile_flow(
    source: str,
    func_name: str,
    module: ModuleType,
) -> tuple[str, ProgramBlock]:
    transpiled = transpile_source(source, module)

    exec_ns: dict[str, Any] = vars(module).copy()
    exec(transpiled, exec_ns)

    transpiled_func = exec_ns.get(func_name)
    if transpiled_func is None or not callable(transpiled_func):
        raise ValueError(f"flow function {func_name} not found in transpiled code")

    return func_name, transpiled_func()


def transpile_source(source: str, module: ModuleType) -> str:
    def metadata_func(func_name: str) -> bytes:
        meta = import_metadata(module, func_name)
        return ser_func_metadata_optional(meta)

    return libdpsl.transpile(source, metadata_func)
