from typing import Any
from deepslate.errors import BlockError


def http_listen(
    method: str,
    url: str,
) -> bytes | BlockError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def http_request(
    method: str,
    url: str,
    headers: dict[str, str],
    data: bytes,
) -> bytes | BlockError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def sleep(duration: float) -> None:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_marshal(value: Any) -> bytes | BlockError:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )


def json_unmarshal[T](serialized: bytes, _type: type[T]) -> T:
    raise NotImplementedError(
        "this is a stub function that is expected to be removed by the transpiler"
    )
