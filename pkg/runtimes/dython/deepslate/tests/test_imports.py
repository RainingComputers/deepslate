from typing import Any, Callable, TypeVar

from deepslate.blocks import SyncBlock
from deepslate.imports import block, pure
from deepslate.errors import DSError
from deepslate.types import Context, FuncType


def test_block_function_must_have_at_least_one_parameter() -> None:
    def bad_impl() -> None:
        pass

    @block(bad_impl)
    def stub() -> None:
        pass

    assert (
        "block function bad_impl must have at least two parameters" in stub.metadata.err
    )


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


def test_parameter_is_not_a_function() -> None:
    def bad_impl(line: int, arg: str) -> None:
        pass

    @block(bad_impl)
    def stub(x: str) -> None:
        pass

    assert "parameter 1 of bad_impl is not a function" in stub.metadata.err


def test_function_must_have_at_most_one_type_parameter() -> None:
    def impl(line: int, arg: Callable[[Context], str]) -> None:
        pass

    @block(impl)
    def stub[T, U](x: str) -> None:
        pass

    assert "function stub must have at most one type parameter" in stub.metadata.err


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


def test_block_function_must_have_at_least_two_parameters() -> None:
    def bad_impl(line: int) -> None:
        pass

    @block(bad_impl)
    def stub() -> None:
        pass

    assert (
        "block function bad_impl must have at least two parameters" in stub.metadata.err
    )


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


def test_unsupported_type_param_syntax() -> None:
    T = TypeVar("T")

    @pure
    def stub(x: T) -> None:  # type: ignore[type-var]
        pass

    assert "unsupported type param syntax" in stub.metadata.err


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
