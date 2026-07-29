from typing import Any

import msgspec

Struct = msgspec.Struct
Raw = msgspec.Raw


def enc_hook(obj: Any) -> Any:
    dump = getattr(type(obj), "model_dump", None)
    if callable(dump):
        return obj.model_dump()

    raise NotImplementedError(f"cannot serialize {type(obj)!r}")


def dec_hook(typ: type, obj: Any) -> Any:
    validate = getattr(typ, "model_validate", None)
    if callable(validate):
        return validate(obj)

    raise NotImplementedError(f"cannot deserialize into {typ!r}")


_msgpack_encoder = msgspec.msgpack.Encoder(enc_hook=enc_hook)
_msgpack_decoder = msgspec.msgpack.Decoder()
_json_encoder = msgspec.json.Encoder(enc_hook=enc_hook)


def msgpack_encode(value: Any) -> bytes:
    return _msgpack_encoder.encode(value)


def msgpack_decode(data: bytes, type_: Any = object) -> Any:
    if type_ is object:
        return _msgpack_decoder.decode(data)

    return msgspec.msgpack.decode(data, type=type_, dec_hook=dec_hook)


def json_encode(value: Any) -> bytes:
    return _json_encoder.encode(value)


def json_decode(data: bytes, type_: Any) -> Any:
    return msgspec.json.decode(data, type=type_, dec_hook=dec_hook)
