import ast
import inspect
import textwrap
from types import ModuleType, UnionType
from typing import Any, Callable, TypeVar, get_args, get_origin

from deepslate.errors import DSError
from deepslate.platform import Context
from deepslate.serialize import FuncMetadata, FuncMetadataOptional, FuncType


BASE_TYPES = {str: "str", int: "int", float: "float", bytes: "bytes", bool: "bool"}


class DeepslateAnnotated[**P, R]:
    def __init__(
        self,
        func: Callable[P, R],
        metadata: FuncMetadata,
        impl: Callable[..., Any] | None = None,
    ) -> None:
        self._func = func
        self.metadata = metadata
        self.impl: Callable[..., Any] = impl if impl is not None else func

        self.__name__ = func.__name__
        self.__type_params__ = getattr(func, "__type_params__", ())

    def __call__(self, *args: P.args, **kwargs: P.kwargs) -> R:
        return self._func(*args, **kwargs)

    def __getitem__(self, item: Any) -> "DeepslateAnnotated[P, R]":
        return self


def import_metadata(module: ModuleType, func_name: str) -> FuncMetadataOptional:
    func = getattr(module, func_name, None)

    if not isinstance(func, DeepslateAnnotated):
        return FuncMetadataOptional(ok=False, metadata=None)

    return FuncMetadataOptional(ok=True, metadata=func.metadata)


def mark_pure[**P, R](
    func: Callable[P, R],
) -> DeepslateAnnotated[P, R]:
    return DeepslateAnnotated(func, non_block_func_metadata(func, FuncType.PURE))


def mark_impure[**P, R](
    func: Callable[P, R],
) -> DeepslateAnnotated[P, R]:
    return DeepslateAnnotated(func, non_block_func_metadata(func, FuncType.IMPURE))


def mark_block[**P, R](
    impl_func: Callable[..., Any], stub_func: Callable[P, R]
) -> DeepslateAnnotated[P, R]:
    return DeepslateAnnotated(
        stub_func, block_func_metadata(impl_func, stub_func), impl=impl_func
    )


def non_block_func_metadata(func: Callable, func_type: FuncType) -> FuncMetadata:
    name = func.__name__

    args, ret, type_arg, err = dython_func_type(name, func)
    if err:
        return FuncMetadata(func_type=func_type, err=err)

    return FuncMetadata(
        func_type=func_type, err="", args=args, ret=ret, type_arg=type_arg
    )


def block_func_metadata(
    impl_func: Callable,
    stub_func: Callable,
) -> FuncMetadata:
    impl_name = impl_func.__name__
    stub_name = stub_func.__name__
    stub_sig = inspect.signature(stub_func)
    impl_sig = inspect.signature(impl_func)
    impl_params = list(impl_sig.parameters.values())
    stub_params = list(stub_sig.parameters.values())

    err = block_return(impl_name, impl_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    if has_decorator(impl_func):
        return FuncMetadata(
            func_type=FuncType.BLOCK,
            err=f"impl function {impl_name} must not have a decorator",
            impl_name=impl_name,
        )

    if len(impl_params) < 1:
        return FuncMetadata(
            func_type=FuncType.BLOCK,
            err=f"block function {impl_name} must have at least one parameter",
            impl_name=impl_name,
        )

    err = line_int(impl_name, impl_params[0])
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    args, ret, type_arg, err = dython_func_type(stub_name, stub_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    ctx_type, err = context_arg(impl_name, impl_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    err = block_func_sig(
        stub_name,
        impl_name,
        stub_sig,
        impl_params,
        stub_params,
        ctx_type,
        ret,
    )
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    if type_arg:
        stub_type_params: tuple[Any, ...] = getattr(stub_func, "__type_params__", ())
        impl_type_params: tuple[Any, ...] = getattr(impl_func, "__type_params__", ())

        if impl_type_params:
            expected_tp = str(stub_type_params[0])
            actual_tp = str(impl_type_params[0])

            if expected_tp != actual_tp:
                return FuncMetadata(
                    func_type=FuncType.BLOCK,
                    err=f"type parameter of {impl_name} does not match stub {stub_name}",
                    impl_name=impl_name,
                )

    return FuncMetadata(
        func_type=FuncType.BLOCK,
        err="",
        args=args,
        ret=ret,
        type_arg=type_arg,
        impl_name=impl_name,
    )


def block_func_sig(
    stub_name: str,
    impl_name: str,
    stub_sig: inspect.Signature,
    impl_params: list[inspect.Parameter],
    stub_params: list[inspect.Parameter],
    ctx_type: Any,
    ret: str,
) -> str:
    expected_len = block_func_param_len(stub_params, ret)
    if len(impl_params) != expected_len:
        return (
            f"parameter count {len(impl_params)}"
            f" of {impl_name} does not match stub {stub_name}"
        )

    for i in range(len(stub_params)):
        if isinstance(stub_params[i].annotation, TypeVar):
            continue

        expected = context_func_type(ctx_type, stub_params[i].annotation)
        actual = impl_params[i + 1].annotation

        if str(expected) != str(actual):
            return f"parameter {i + 1} of {impl_name} does not match stub {stub_name}"

    if ret:
        stub_ret = stub_sig.return_annotation

        if not isinstance(stub_ret, TypeVar):
            expected = context_ret_func_type(ctx_type, stub_ret)
            actual = impl_params[-1].annotation

            if str(expected) != str(actual):
                return f"ret parameter of {impl_name} does not match stub {stub_name}"

    return ""


def block_func_param_len(
    stub_params: list[inspect.Parameter],
    ret: str,
) -> int:
    if ret:
        return 1 + len(stub_params) + 1

    return 1 + len(stub_params)


def dython_func_type(
    name: str,
    func: Callable,
) -> tuple[list[str], str, str, str]:
    sig = inspect.signature(func)

    param_types = [param.annotation for param in sig.parameters.values()]
    args, err = dython_tuple_type(param_types, 0)
    if err:
        return [], "", "", err

    ret, err = dython_type(sig.return_annotation)
    if err:
        return [], "", "", err

    type_arg, err = dython_type_param(name, func)
    if err:
        return [], "", "", err

    return args, ret, type_arg, ""


def dython_tuple_type(
    annotations: list[type],
    start: int,
) -> tuple[list[str], str]:
    result: list[str] = []

    for i in range(start, len(annotations)):
        typ, err = dython_type(annotations[i])
        if err:
            return [], err

        result.append(typ)

    return result, ""


def dython_type(annotation: Any) -> tuple[str, str]:
    if annotation is None or annotation is inspect.Parameter.empty:
        return "", ""

    if annotation in BASE_TYPES:
        return BASE_TYPES[annotation], ""

    if annotation is Any:
        return "any", ""

    if isinstance(annotation, TypeVar):
        return annotation.__name__, ""

    origin = get_origin(annotation)

    if origin is UnionType:
        args = get_args(annotation)
        if len(args) == 2 and (args[1] is DSError or args[1] is type(None)):
            return dython_type(args[0])

    if origin is list:
        args = get_args(annotation)
        if args:
            inner, err = dython_type(args[0])
            if err:
                return "", err

            return f"list[{inner}]", ""

    if origin is dict:
        args = get_args(annotation)
        if len(args) == 2:
            key, err = dython_type(args[0])
            if err:
                return "", err

            val, err = dython_type(args[1])
            if err:
                return "", err

            return f"dict[{key},{val}]", ""

    return "", f"unsupported type {annotation}"


def dython_type_param(name: str, func: Callable) -> tuple[str, str]:
    type_params: tuple[Any, ...] = getattr(func, "__type_params__", ())

    if len(type_params) == 0:
        return "", ""

    if len(type_params) > 1:
        return "", f"function {name} must have at most one type parameter"

    return type_params[0].__name__, ""


def line_int(name: str, param: inspect.Parameter) -> str:
    if param.name == "line" and param.annotation is int:
        return ""

    return f"first parameter of {name} must be 'line int'"


def block_return(name: str, impl_func: Callable) -> str:
    sig = inspect.signature(impl_func)
    ret_annotation = sig.return_annotation

    if ret_annotation is inspect.Parameter.empty:
        return f"block function {name} must have exactly one return value"

    if not block_type(ret_annotation):
        return f"return type of {name} must be a Block type"

    return ""


def context_arg(
    name: str,
    func: Callable,
) -> tuple[Any, str]:
    sig = inspect.signature(func)
    impl_params = list(sig.parameters.values())

    if len(impl_params) < 2:
        return None, f"block function {name} must have at least two parameters"

    callback_annotation = impl_params[1].annotation
    origin = get_origin(callback_annotation)

    if origin is None or not issubclass(origin, Callable):  # type: ignore[arg-type]
        return None, f"parameter 1 of {name} is not a function"

    callback_args = get_args(callback_annotation)

    if len(callback_args) < 2 or len(callback_args[0]) < 1:
        return None, f"parameter 1 of {name} must have at least one parameter"

    ctx_type = callback_args[0][0]

    if ctx_type is not Context:
        return None, f"first parameter of {name} must be Context"

    return ctx_type, ""


def has_decorator(func: Callable) -> bool:
    source = inspect.getsource(func)
    source = textwrap.dedent(source)
    tree = ast.parse(source)
    fd = tree.body[0]

    if isinstance(fd, ast.FunctionDef):
        return len(fd.decorator_list) > 0

    return False


def block_type(type_: Any) -> bool:
    if type_ is type(None) or type_ is None:
        return True

    return inspect.isclass(type_) and type_.__name__.endswith("Block")


def context_func_type(ctx: Any, param: Any) -> Any:
    return Callable[[ctx], param]


def context_ret_func_type(ctx: Any, ret: Any) -> Any:
    return Callable[[ctx, ret], None]
