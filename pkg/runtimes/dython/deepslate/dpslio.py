from deepslate.constants import _STUB_MSG


class Queue[T]:
    async def put(self, item: T) -> None:
        raise NotImplementedError(_STUB_MSG)

    async def get(self) -> T:
        raise NotImplementedError(_STUB_MSG)


class Lock:
    async def acquire(self) -> None:
        raise NotImplementedError(_STUB_MSG)

    async def release(self) -> None:
        raise NotImplementedError(_STUB_MSG)


class WaitGroup:
    def add(self, n: int) -> None:
        raise NotImplementedError(_STUB_MSG)

    async def done(self) -> None:
        raise NotImplementedError(_STUB_MSG)

    async def wait(self) -> None:
        raise NotImplementedError(_STUB_MSG)


def create_task(coro: object) -> None:
    raise NotImplementedError(_STUB_MSG)


select = object()
