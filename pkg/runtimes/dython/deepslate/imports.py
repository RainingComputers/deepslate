import ast
import collections.abc
import dataclasses
import inspect
import textwrap
from types import ModuleType, UnionType
from typing import Any, Callable, TypeVar, Union, get_args, get_origin

from deepslate import blocks, dpslio
from deepslate.errors import DSError
from deepslate.serde import Struct
from deepslate.types import Context, FuncMetadata, FuncMetadataOptional, FuncType


BASIC_TYPES = {str: "str", int: "int", float: "float", bytes: "bytes", bool: "bool"}


class DeepslateAnnotated[**P, R]:
    def __init__(
        self,
        func: Callable[P, Any],
        metadata: FuncMetadata,
        impl: Callable[..., Any],
    ) -> None:
        self._func = func
        self.metadata = metadata
        self.impl = impl

        self.__name__ = func.__name__
        self.__type_params__ = getattr(func, "__type_params__", ())

    def __call__(self, *args: P.args, **kwargs: P.kwargs) -> R:
        return self._func(*args, **kwargs)

    def __getitem__(self, _item: Any) -> "DeepslateAnnotated[P, R]":
        return self


def import_metadata(module: ModuleType, func_name: str) -> FuncMetadataOptional:
    func = getattr(module, func_name, None)

    if not isinstance(func, DeepslateAnnotated):
        return FuncMetadataOptional(ok=False, metadata=None)

    return FuncMetadataOptional(ok=True, metadata=func.metadata)


def pure[**P, R](func: Callable[P, R]) -> DeepslateAnnotated[P, R]:
    return _mark_pure(func)


def impure[**P, R](
    func: Callable[P, R],
) -> DeepslateAnnotated[P, collections.abc.Coroutine[Any, Any, R]]:
    return _mark_impure(func)


def block[**P, R](
    impl_fn: Callable[..., Any],
) -> Callable[
    [Callable[P, R]],
    DeepslateAnnotated[P, collections.abc.Coroutine[Any, Any, R]],
]:
    def decorator(
        stub_func: Callable[P, R],
    ) -> DeepslateAnnotated[P, collections.abc.Coroutine[Any, Any, R]]:
        return _mark_block(impl_fn, stub_func)

    return decorator


def mark_program(func: Callable, impl: Callable) -> DeepslateAnnotated:
    meta = _non_block_func_metadata(func, FuncType.PROGRAM, allow_sync_primitives=True)
    return DeepslateAnnotated(impl, meta, impl)


def _mark_pure[**P, R](func: Callable[P, R]) -> DeepslateAnnotated[P, R]:
    return DeepslateAnnotated(func, _non_block_func_metadata(func, FuncType.PURE), func)


def _mark_impure[**P, R](
    func: Callable[P, R],
) -> DeepslateAnnotated[P, collections.abc.Coroutine[Any, Any, R]]:
    return DeepslateAnnotated(func, _non_block_func_metadata(func, FuncType.IMPURE), func)


def _mark_block[**P, R](
    impl_func: Callable[..., Any], stub_func: Callable[P, R]
) -> DeepslateAnnotated[P, collections.abc.Coroutine[Any, Any, R]]:
    return DeepslateAnnotated(
        stub_func, _block_func_metadata(impl_func, stub_func), impl=impl_func
    )


def _non_block_func_metadata(
    func: Callable, func_type: FuncType, allow_sync_primitives: bool = False
) -> FuncMetadata:
    name = func.__name__

    args, arg_names, ret, type_arg, err = _dython_func_type(
        name, func, allow_sync_primitives=allow_sync_primitives
    )
    if err:
        return FuncMetadata(func_type=func_type, err=err)

    return FuncMetadata(
        func_type=func_type,
        err="",
        args=args,
        arg_names=arg_names,
        ret=ret,
        type_arg=type_arg,
        impl_name=name,
    )


def _block_func_metadata(impl_func: Callable, stub_func: Callable) -> FuncMetadata:
    impl_name = impl_func.__name__
    stub_name = stub_func.__name__
    impl_sig = inspect.signature(impl_func)
    stub_sig = inspect.signature(stub_func)

    if _has_decorator(impl_func):
        return FuncMetadata(
            func_type=FuncType.BLOCK,
            err=f"impl function {impl_name} must not have a decorator",
            impl_name=impl_name,
        )

    args, arg_names, ret, type_arg, err = _dython_func_type(stub_name, stub_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    ctx_type, err = _context_arg(impl_name, impl_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    err = _block_func_type_params(stub_name, impl_name, stub_func, impl_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    err = _block_func_params(stub_name, impl_name, stub_sig, impl_sig, ctx_type, ret)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    err = _block_func_return(impl_name, impl_func)
    if err:
        return FuncMetadata(func_type=FuncType.BLOCK, err=err, impl_name=impl_name)

    return FuncMetadata(
        func_type=FuncType.BLOCK,
        err="",
        args=args,
        arg_names=arg_names,
        ret=ret,
        type_arg=type_arg,
        impl_name=impl_name,
    )


def _block_func_params(
    stub_name: str,
    impl_name: str,
    stub_sig: inspect.Signature,
    impl_sig: inspect.Signature,
    ctx_type: Any,
    ret: str,
) -> str:
    impl_params = list(impl_sig.parameters.values())
    stub_params = list(stub_sig.parameters.values())

    expected_len = _block_func_param_len(stub_params, ret)
    if len(impl_params) != expected_len:
        return (
            f"parameter count {len(impl_params)}"
            f" of {impl_name} does not match stub {stub_name}"
        )

    err = _line_int(impl_name, impl_params[0])
    if err:
        return err

    for i in range(len(stub_params)):
        expected = _context_func_type(ctx_type, stub_params[i].annotation)
        actual = impl_params[i + 1].annotation

        if str(expected) != str(actual):
            return f"parameter {i + 1} of {impl_name} does not match stub {stub_name}"

    if ret:
        expected = _context_ret_func_type(ctx_type, stub_sig.return_annotation)
        actual = impl_params[-1].annotation

        if str(expected) != str(actual):
            return f"ret parameter of {impl_name} does not match stub {stub_name}"

    return ""


def _block_func_type_params(
    stub_name: str, impl_name: str, stub_func: Callable, impl_func: Callable
) -> str:
    stub_type_params: tuple[Any, ...] = getattr(stub_func, "__type_params__", ())
    impl_type_params: tuple[Any, ...] = getattr(impl_func, "__type_params__", ())

    if len(impl_type_params) != len(stub_type_params):
        return f"number of type parameters of {impl_name} does not match stub {stub_name}"

    for i in range(len(stub_type_params)):
        expected = stub_type_params[i]
        actual = impl_type_params[i]

        if str(expected) != str(actual):
            return f"type parameter of {impl_name} does not match stub {stub_name}"

    return ""


def _block_func_param_len(stub_params: list[inspect.Parameter], ret: str) -> int:
    if ret:
        return 1 + len(stub_params) + 1

    return 1 + len(stub_params)


def _dython_func_type(
    name: str, func: Callable, allow_sync_primitives: bool = False
) -> tuple[list[str], list[str], str, str, str]:
    sig = inspect.signature(func)

    err = _func_no_star_params(name, sig)
    if err:
        return [], [], "", "", err

    type_arg, tparam_type, err = _dython_type_param(name, func)
    if err:
        return [], [], "", "", err

    args, err = _dython_func_param_types(
        name, sig, tparam_type, allow_sync_primitives=allow_sync_primitives
    )
    if err:
        return [], [], "", "", err

    ret, err = _dython_type(
        sig.return_annotation,
        allow_any=False,
        allow_sync_primitives=allow_sync_primitives,
    )
    if err:
        return [], [], "", "", err

    arg_names = list(sig.parameters.keys())

    return args, arg_names, ret, type_arg, ""


def _dython_func_param_types(
    name: str,
    sig: inspect.Signature,
    tparam_type: Any,
    allow_sync_primitives: bool = False,
) -> tuple[list[str], str]:
    params = [param.annotation for param in sig.parameters.values()]

    if tparam_type is not None:
        if len(params) == 0 or str(params[-1]) != str(tparam_type):
            return [], f"last parameter of {name} must be 'tparam: {tparam_type}'"

        params = params[:-1]

    return _dython_types(params, 0, allow_sync_primitives=allow_sync_primitives)


def _dython_type_param(name: str, func: Callable) -> tuple[str, Any, str]:
    type_params: tuple[Any, ...] = getattr(func, "__type_params__", ())

    if len(type_params) == 0:
        return "", None, ""

    if len(type_params) > 1:
        return "", None, f"function {name} must have at most one type parameter"

    return type_params[0].__name__, type[type_params[0]], ""


def _dython_types(
    annotations: list[type],
    start: int,
    allow_any: bool = True,
    allow_sync_primitives: bool = False,
) -> tuple[list[str], str]:
    result: list[str] = []

    for i in range(start, len(annotations)):
        type_, err = _dython_type(
            annotations[i], allow_any, allow_sync_primitives=allow_sync_primitives
        )
        if err:
            return [], err

        result.append(type_)

    return result, ""


def _is_pydantic_model(annotation: Any) -> bool:
    return hasattr(annotation, "model_validate") and hasattr(annotation, "model_fields")


def _is_user_struct_type(annotation: Any) -> bool:
    return (
        dataclasses.is_dataclass(annotation)
        or issubclass(annotation, Struct)
        or _is_pydantic_model(annotation)
    )


def _dython_type(
    annotation: Any, allow_any: bool = True, allow_sync_primitives: bool = False
) -> tuple[str, str]:
    if annotation is None or annotation is inspect.Parameter.empty:
        return "", ""

    if annotation in BASIC_TYPES:
        return BASIC_TYPES[annotation], ""

    if annotation is Any and allow_any:
        return "any", ""

    if isinstance(annotation, TypeVar):
        if not annotation.__infer_variance__:
            return "", "unsupported type param syntax"

        return annotation.__name__, ""

    origin = get_origin(annotation)

    if origin is UnionType or origin is Union:
        args = get_args(annotation)
        if _result_union(args):
            return _dython_type(args[0])

    if origin is list:
        args = get_args(annotation)
        if args:
            inner, err = _dython_type(args[0])
            if err:
                return "", err

            return f"list[{inner}]", ""

    if origin is dict:
        args = get_args(annotation)
        if len(args) == 2:
            key, err = _dython_type(args[0])
            if err:
                return "", err

            val, err = _dython_type(args[1])
            if err:
                return "", err

            return f"dict[{key}, {val}]", ""

    if annotation is blocks.HttpListenExclHandle:
        return "ds.HttpListenExclHandle", ""

    if annotation is blocks.WriteRespFuncRef:
        return "ds.WriteRespFuncRef", ""

    if allow_sync_primitives:
        if origin is dpslio.Queue:
            args = get_args(annotation)
            if args:
                inner, err = _dython_type(args[0])
                if err:
                    return "", err

                return f"ds.ChanRef[{inner}]", ""

        if annotation is dpslio.Lock:
            return "ds.MutexRef", ""

        if annotation is dpslio.WaitGroup:
            return "ds.WgRef", ""

    if inspect.isclass(annotation) and _is_user_struct_type(annotation):
        type_params: tuple[Any, ...] = getattr(annotation, "__type_params__", ())
        if len(type_params) > 0:
            return "", (f"type {annotation.__name__}" " must not have type parameters")

        return annotation.__name__, ""

    return "", f"unsupported type {annotation}"


def _func_no_star_params(name: str, sig: inspect.Signature) -> str:
    for param in sig.parameters.values():
        if param.kind == inspect.Parameter.VAR_POSITIONAL:
            return f"function {name} must not have *args"

        if param.kind == inspect.Parameter.VAR_KEYWORD:
            return f"function {name} must not have **kwargs"

    return ""


def _line_int(name: str, param: inspect.Parameter) -> str:
    if param.name == "line" and param.annotation is int:
        return ""

    return f"first parameter of {name} must be 'line int'"


def _block_func_return(name: str, impl_func: Callable) -> str:
    sig = inspect.signature(impl_func)
    ret_annotation = sig.return_annotation

    if ret_annotation is inspect.Parameter.empty:
        return f"block function {name} must have exactly one return value"

    if not (inspect.isclass(ret_annotation) and hasattr(ret_annotation, "is_block")):
        return f"return type of {name} must be a Block type"

    return ""


def _context_arg(name: str, func: Callable) -> tuple[Any, str]:
    sig = inspect.signature(func)
    impl_params = list(sig.parameters.values())

    if len(impl_params) < 2:
        return None, f"block function {name} must have at least two parameters"

    callback_annotation = impl_params[1].annotation
    origin = get_origin(callback_annotation)

    if origin is not collections.abc.Callable:
        return None, f"parameter 1 of {name} is not a function"

    callback_args = get_args(callback_annotation)

    if len(callback_args) < 2:
        return None, f"parameter 1 of {name} must have at least one parameter"

    if callback_args[0] is Ellipsis or not isinstance(callback_args[0], list):
        return None, f"parameter 1 of {name} must not use Callable[..., T] syntax"

    if len(callback_args[0]) < 1:
        return None, f"parameter 1 of {name} must have at least one parameter"

    ctx_type = callback_args[0][0]

    if ctx_type is not Context:
        return None, f"first parameter of {name} must be Context"

    return ctx_type, ""


def _context_func_type(ctx: Any, param: Any) -> Any:
    if get_origin(param) is type:
        return param

    return Callable[[ctx], param]


def _context_ret_func_type(ctx: Any, ret: Any) -> Any:
    return Callable[[ctx, ret], None]


def _result_union(args: tuple[Any, ...]) -> bool:
    return len(args) == 2 and args[1] is DSError


def _has_decorator(func: Callable) -> bool:
    source = inspect.getsource(func)
    source = textwrap.dedent(source)
    tree = ast.parse(source)
    fd = tree.body[0]

    if isinstance(fd, ast.FunctionDef):
        return len(fd.decorator_list) > 0

    return False
