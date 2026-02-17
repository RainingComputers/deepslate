import inspect
import sys
from typing import Any, Callable

from deepslate.imports import (
    DeepslateAnnotated,
    mark_pure,
    mark_impure,
    mark_block,
)
from deepslate.transpile import transpile_flow


def pure[**P, R](func: Callable[P, R]) -> DeepslateAnnotated[P, R]:
    return mark_pure(func)


def impure[**P, R](func: Callable[P, R]) -> DeepslateAnnotated[P, R]:
    return mark_impure(func)


def block[**P, R](
    impl_fn: Callable[..., Any],
) -> Callable[[Callable[P, R]], DeepslateAnnotated[P, R]]:
    def decorator(stub_func: Callable[P, R]) -> DeepslateAnnotated[P, R]:
        return mark_block(impl_fn, stub_func)

    return decorator


def flow(func: Callable) -> Callable[[], Any]:
    module = sys.modules[func.__module__]

    source = inspect.getsource(func)
    source = source.replace("@flow", "").lstrip()

    func_name = func.__name__

    _, program = transpile_flow(source, func_name, module)

    def wrapper() -> Any:
        return program

    return wrapper
