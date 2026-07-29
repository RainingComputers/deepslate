from dataclasses import dataclass

import msgspec
import pydantic

from deepslate.context import Context
from deepslate.types import ser_ctx, deser_ctx
from deepslate.blocks import _encode_chan_val, _decode_chan_val
from deepslate.errors import DSError


@dataclass
class DataPoint:
    a: int
    b: str


class StructPoint(msgspec.Struct):
    a: int
    b: str


class ModelPoint(pydantic.BaseModel):
    a: int
    b: str


def _context(name: str, value: object, tparam: type) -> object:
    ctx = Context()
    ctx.set_var(name, value)

    restored = deser_ctx(ser_ctx(ctx))

    return restored.get_var(name, tparam)


def test_context_dataclass() -> None:
    value = DataPoint(a=1, b="x")
    assert _context("d", value, DataPoint) == value


def test_context_struct() -> None:
    value = StructPoint(a=2, b="y")
    assert _context("s", value, StructPoint) == value


def test_context_pydantic() -> None:
    value = ModelPoint(a=3, b="z")
    assert _context("m", value, ModelPoint) == value


def test_context_primitives() -> None:
    ctx = Context()
    ctx.set_var("i", 7)
    ctx.set_var("f", 1.5)
    ctx.set_var("b", True)
    ctx.set_var("s", "hello")
    ctx.set_var("raw", b"bytes")
    ctx.set_var("none", None)
    ctx.set_var("err", DSError("boom"))

    restored = deser_ctx(ser_ctx(ctx))

    assert restored.get_var("i", int) == 7
    assert restored.get_var("f", float) == 1.5
    assert restored.get_var("b", bool) is True
    assert restored.get_var("s", str) == "hello"
    assert restored.get_var("raw", bytes) == b"bytes"
    assert restored.get_var("none", object) is None

    err = restored.get_var("err", DSError)
    assert isinstance(err, DSError)
    assert err.message == "boom"


def test_channel_struct() -> None:
    value = StructPoint(a=4, b="p")
    assert _decode_chan_val(_encode_chan_val(value), StructPoint) == value


def test_channel_pydantic() -> None:
    value = ModelPoint(a=5, b="q")
    assert _decode_chan_val(_encode_chan_val(value), ModelPoint) == value


def test_channel_pydantic_result_union() -> None:
    value = ModelPoint(a=6, b="r")
    data = _encode_chan_val(value)
    assert _decode_chan_val(data, ModelPoint | DSError) == value


def test_channel_error() -> None:
    result = _decode_chan_val(_encode_chan_val(DSError("nope")), int)
    assert isinstance(result, DSError)
    assert result.message == "nope"
