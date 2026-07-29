import types
from dataclasses import dataclass
from typing import Any, Callable, TypeVar

import msgspec
import pydantic

from deepslate import dpslio
from deepslate.blocks import SyncBlock
from deepslate.imports import (
    DeepslateAnnotated,
    block,
    import_metadata,
    impure,
    mark_program,
    pure,
)
from deepslate.errors import DSError
from deepslate.types import Context, FuncType


def test_import_metadata_for_plain_func() -> None:
    def my_func(x: str) -> str:
        return x

    module = types.ModuleType("fake")
    module.my_func = my_func  # type: ignore[attr-defined]

    result = import_metadata(module, "my_func")
    assert result.ok is False
    assert result.metadata is None


def test_import_metadata_for_missing_func() -> None:
    module = types.ModuleType("fake")
    result = import_metadata(module, "nonexistent")
    assert result.ok is False


def test_func_no_star_args() -> None:
    @pure
    def stub(*args: str) -> None:
        pass

    assert "must not have *args" in stub.metadata.err


def test_func_no_star_kwargs() -> None:
    @pure
    def stub(**kwargs: str) -> None:
        pass

    assert "must not have **kwargs" in stub.metadata.err


def test_unsupported_type_param_syntax() -> None:
    T = TypeVar("T")

    @pure
    def stub(x: T) -> None:  # type: ignore[type-var]
        pass

    assert "unsupported type param syntax" in stub.metadata.err


def test_pure_tparam_must_be_last_param() -> None:
    @pure
    def func[T](tparam: type[T], x: str) -> None:  # type: ignore[type-var]
        pass

    assert "last parameter" in func.metadata.err


def test_pure_generic_dataclass_rejected() -> None:
    @dataclass
    class BadData[T]:
        x: T

    @pure
    def func(data: BadData) -> None:
        pass

    assert "must not have type parameters" in func.metadata.err


def test_impl_must_not_have_a_decorator() -> None:
    def noop(f: Any) -> Any:
        return f

    @noop
    def bad_impl(line: int, arg: Callable[[Context], str]) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "impl function bad_impl must not have a decorator" in stub.metadata.err


def test_function_must_have_at_most_one_type_parameter() -> None:
    def impl(line: int, arg: Callable[[Context], str]) -> None:
        pass

    @block(impl)
    def stub[T, U](x: str) -> None:
        pass

    assert "function stub must have at most one type parameter" in stub.metadata.err


def test_unsupported_stub_type() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
    ) -> None:
        pass

    @block(impl)
    def stub(x: object) -> None:
        pass

    assert "unsupported type" in stub.metadata.err


def test_block_function_must_have_at_least_one_parameter() -> None:
    def bad_impl() -> None:
        pass

    @block(bad_impl)
    def stub() -> None:
        pass

    assert (
        "block function bad_impl must have at least two parameters" in stub.metadata.err
    )


def test_block_function_must_have_at_least_two_parameters() -> None:
    def bad_impl(line: int) -> None:
        pass

    @block(bad_impl)
    def stub() -> None:
        pass

    assert (
        "block function bad_impl must have at least two parameters" in stub.metadata.err
    )


def test_parameter_is_not_a_function() -> None:
    def bad_impl(line: int, arg: str) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "parameter 1 of bad_impl is not a function" in stub.metadata.err


def test_callback_must_not_use_ellipsis_syntax() -> None:
    def bad_impl(
        line: int,
        arg: Callable[..., str],
    ) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert (
        "parameter 1 of bad_impl must not use Callable[..., T] syntax"
        in stub.metadata.err
    )


def test_callback_must_have_at_least_one_parameter() -> None:
    def bad_impl(
        line: int,
        arg: Callable[[], str],
    ) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "parameter 1 of bad_impl must have at least one parameter" in stub.metadata.err


def test_callback_first_parameter_must_be_context() -> None:
    def bad_impl(
        line: int,
        arg: Callable[[int], str],
    ) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "first parameter of bad_impl must be Context" in stub.metadata.err


def test_type_parameter_count_mismatch() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], bytes],
    ) -> SyncBlock:
        raise NotImplementedError

    @block(impl)
    def stub[T](x: bytes, tparam: type[T]) -> None:
        pass

    assert (
        "number of type parameters of impl does not match stub stub" in stub.metadata.err
    )


def test_type_parameter_mismatch() -> None:
    def impl[U](
        line: int,
        arg: Callable[[Context], str],
        tparam: type[U],
    ) -> None:
        pass

    @block(impl)
    def stub[T](x: str, tparam: type[T]) -> None:
        pass

    assert "type parameter of impl does not match stub stub" in stub.metadata.err


def test_first_parameter_must_be_line_int() -> None:
    def bad_impl(ctx: str, arg: Callable[[Context], str]) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "first parameter of bad_impl must be 'line int'" in stub.metadata.err


def test_first_parameter_line_must_be_of_type_int() -> None:
    def bad_impl(line: str, arg: Callable[[Context], str]) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "first parameter of bad_impl must be 'line int'" in stub.metadata.err


def test_param_count_mismatch() -> None:
    def impl(
        line: int,
        ret_fn: Callable[[Context, str], None],
    ) -> None:
        pass

    @block(impl)
    def stub(x: str) -> str:
        raise NotImplementedError

    assert "parameter count 2 of impl does not match stub stub" in stub.metadata.err


def test_return_count_mismatch() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
    ) -> None:
        pass

    @block(impl)
    def stub(x: str) -> str:
        raise NotImplementedError

    assert "parameter count 2 of impl does not match stub stub" in stub.metadata.err


def test_ret_parameter_must_be_last() -> None:
    def bad_impl(
        line: int,
        ret_fn: Callable[[Context, str], None],
        arg: Callable[[Context], str],
    ) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> str:
        raise NotImplementedError

    assert "parameter 1 of bad_impl does not match stub stub" in stub.metadata.err


def test_param_type_mismatch() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
        ret_fn: Callable[[Context, str], None],
    ) -> None:
        pass

    @block(impl)
    def stub(x: int) -> str:
        raise NotImplementedError

    assert "parameter 1 of impl does not match stub stub" in stub.metadata.err


def test_return_type_mismatch() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
        ret_fn: Callable[[Context, str], None],
    ) -> None:
        pass

    @block(impl)
    def stub(x: str) -> int:
        raise NotImplementedError

    assert "ret parameter of impl does not match stub stub" in stub.metadata.err


def test_block_function_must_have_return_annotation() -> None:
    def bad_impl(line: int, arg: Callable[[Context], str]) -> None:
        pass

    bad_impl.__annotations__.pop("return")

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert (
        "block function bad_impl must have exactly one return value" in stub.metadata.err
    )


def test_return_type_must_be_block_type() -> None:
    def bad_impl(line: int, arg: Callable[[Context], str]) -> str:
        return ""

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "return type of bad_impl must be a Block type" in stub.metadata.err


def test_annotated_call_delegates_to_wrapped_func() -> None:
    @pure
    def add(a: int, b: int) -> int:
        return a + b

    assert add(1, 2) == 3


def test_annotated_getitem_returns_self() -> None:
    @pure
    def identity(x: str) -> str:
        return x

    result = identity[int]
    assert isinstance(result, DeepslateAnnotated)


def test_import_metadata_for_annotated_func() -> None:
    @pure
    def my_func(x: str) -> str:
        return x

    module = types.ModuleType("fake")
    module.my_func = my_func  # type: ignore[attr-defined]

    result = import_metadata(module, "my_func")
    assert result.ok is True
    assert result.metadata is not None
    assert result.metadata.func_type == FuncType.PURE


def test_pure_no_params_no_return() -> None:
    @pure
    def noop() -> None:
        pass

    assert noop.metadata.err == ""
    assert noop.metadata.args == []
    assert noop.metadata.ret == ""


def test_pure_all_basic_types() -> None:
    @pure
    def func(a: str, b: int, c: float, d: bytes, e: bool) -> str:
        return ""

    meta = func.metadata
    assert meta.err == ""
    assert meta.args == ["str", "int", "float", "bytes", "bool"]
    assert meta.arg_names == ["a", "b", "c", "d", "e"]
    assert meta.ret == "str"


def test_pure_list_type() -> None:
    @pure
    def func(x: list[str]) -> list[int]:
        return []

    assert func.metadata.err == ""
    assert func.metadata.args == ["list[str]"]
    assert func.metadata.ret == "list[int]"


def test_pure_dict_type() -> None:
    @pure
    def func(x: dict[str, int]) -> dict[str, bool]:
        return {}

    assert func.metadata.err == ""
    assert func.metadata.args == ["dict[str, int]"]
    assert func.metadata.ret == "dict[str, bool]"


def test_pure_result_union_unwraps_dserror() -> None:
    @pure
    def func(x: str) -> str | DSError:
        return ""

    assert func.metadata.err == ""
    assert func.metadata.ret == "str"


def test_pure_dataclass_param_and_return() -> None:
    @dataclass
    class MyData:
        x: int
        y: str

    @pure
    def func(data: MyData) -> MyData:
        return data

    assert func.metadata.err == ""
    assert func.metadata.args == ["MyData"]
    assert func.metadata.ret == "MyData"


def test_pure_struct_param_and_return() -> None:
    class MyStruct(msgspec.Struct):
        x: int
        y: str

    @pure
    def func(data: MyStruct) -> MyStruct:
        return data

    assert func.metadata.err == ""
    assert func.metadata.args == ["MyStruct"]
    assert func.metadata.ret == "MyStruct"


def test_pure_pydantic_param_and_return() -> None:
    class MyModel(pydantic.BaseModel):
        x: int
        y: str

    @pure
    def func(data: MyModel) -> MyModel:
        return data

    assert func.metadata.err == ""
    assert func.metadata.args == ["MyModel"]
    assert func.metadata.ret == "MyModel"


def test_pure_any_param() -> None:
    @pure
    def func(x: Any) -> None:
        pass

    assert func.metadata.err == ""
    assert func.metadata.args == ["any"]


def test_pure_with_type_param() -> None:
    @pure
    def func[T](x: str, tparam: type[T]) -> T:  # type: ignore[type-var]
        raise NotImplementedError

    meta = func.metadata
    assert meta.err == ""
    assert meta.type_arg == "T"
    assert meta.args == ["str"]


def test_impure_metadata() -> None:
    @impure
    def do_io(x: str) -> str:
        return x

    assert do_io.metadata.func_type == FuncType.IMPURE
    assert do_io.metadata.err == ""
    assert do_io.metadata.args == ["str"]
    assert do_io.metadata.ret == "str"


def test_valid_block_passes() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
        ret_fn: Callable[[Context, str], None],
    ) -> SyncBlock:
        raise NotImplementedError

    @block(impl)
    def stub(x: str) -> str:
        raise NotImplementedError

    meta = stub.metadata
    assert meta.func_type == FuncType.BLOCK
    assert meta.err == ""
    assert meta.impl_name == "impl"
    assert meta.args == ["str"]
    assert meta.ret == "str"


def test_valid_block_with_type_param() -> None:
    def impl[T](
        line: int,
        data: Callable[[Context], bytes],
        tparam: type[T],
        ret_fn: Callable[[Context, T | DSError], None],
    ) -> SyncBlock:
        raise NotImplementedError

    @block(impl)
    def stub[T](x: bytes, tparam: type[T]) -> T | DSError:  # type: ignore[type-var]
        raise NotImplementedError

    meta = stub.metadata
    assert meta.func_type == FuncType.BLOCK
    assert meta.err == ""


def test_valid_block_without_return() -> None:
    def impl(
        line: int,
        arg: Callable[[Context], str],
    ) -> SyncBlock:
        raise NotImplementedError

    @block(impl)
    def stub(x: str) -> None:
        pass

    meta = stub.metadata
    assert meta.func_type == FuncType.BLOCK
    assert meta.err == ""
    assert meta.args == ["str"]
    assert meta.ret == ""


def test_mark_program_metadata() -> None:
    def my_program(lock: dpslio.Lock, wg: dpslio.WaitGroup) -> None:
        pass

    def my_impl(lock: dpslio.Lock, wg: dpslio.WaitGroup) -> None:
        pass

    annotated = mark_program(my_program, my_impl)
    assert annotated.metadata.func_type == FuncType.PROGRAM
    assert annotated.metadata.err == ""


def test_program_sync_primitives_queue_lock_waitgroup() -> None:
    def my_program(q: dpslio.Queue[str], lock: dpslio.Lock, wg: dpslio.WaitGroup) -> None:
        pass

    def my_impl(q: dpslio.Queue[str], lock: dpslio.Lock, wg: dpslio.WaitGroup) -> None:
        pass

    annotated = mark_program(my_program, my_impl)
    assert annotated.metadata.err == ""
    assert annotated.metadata.args == ["ds.ChanRef[str]", "ds.MutexRef", "ds.WgRef"]
