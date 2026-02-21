from typing import Protocol, Callable
from dataclasses import dataclass

from deepslate.errors import DSError
from deepslate.types import (
    CheckpointEvent,
    SpawnEvent,
    Context,
    Event,
    EventNotify,
    ser_ctx,
)


StartFunc = Callable[[Context], Event | DSError]
TriggerFunc = Callable[[Context, EventNotify], DSError | None]


@dataclass
class Future:
    start: StartFunc
    trigger: TriggerFunc


class Block(Protocol):
    def is_block(self) -> None: ...


@dataclass
class BodyBlock:
    line: int
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class BodyLabeledBlock:
    label: str
    line: int
    stmts: list[Block]

    def is_block(self) -> None:
        pass


@dataclass
class AwaitBlock:
    fut: Future
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class SyncBlock:
    stmt: Callable[[Context], None]
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class RetBlock:
    stmt: Callable[[Context], None]
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class IfBlock:
    expr: Callable[[Context], bool]
    yes: Block
    no: Block
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class PassBlock:
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class GotoBlock:
    name: str
    line: int

    def is_block(self) -> None:
        pass


@dataclass
class ProgramBlock:
    body: Block
    source: str
    name: str

    def is_block(self) -> None:
        pass


def body(line: int, *stmts: Block) -> BodyBlock:
    return BodyBlock(line=line, stmts=list(stmts))


def body_labeled(line: int, label: str, *stmts: Block) -> BodyLabeledBlock:
    return BodyLabeledBlock(label=label, line=line, stmts=list(stmts))


def await_block(line: int, start: StartFunc, trigger: TriggerFunc) -> AwaitBlock:
    return AwaitBlock(fut=Future(start=start, trigger=trigger), line=line)


def sync(line: int, stmt: Callable[[Context], None]) -> SyncBlock:
    return SyncBlock(stmt=stmt, line=line)


def ret(line: int, stmt: Callable[[Context], None]) -> RetBlock:
    return RetBlock(stmt=stmt, line=line)


def if_(line: int, expr: Callable[[Context], bool], yes: Block, no: Block) -> IfBlock:
    return IfBlock(expr=expr, yes=yes, no=no, line=line)


def pass_block(line: int) -> PassBlock:
    return PassBlock(line=line)


def goto(line: int, name: str) -> GotoBlock:
    return GotoBlock(name=name, line=line)


def impure_block(
    line: int,
    stmt: Callable[[Context], None],
) -> AwaitBlock:
    def _trigger(ctx: Context, notify: EventNotify) -> None:
        stmt(ctx)

    return await_block(
        line,
        lambda ctx: CheckpointEvent(id=ctx.gen_key()),
        _trigger,
    )


def sub_program(
    line: int,
    program_name: str,
    args_fn: Callable[[Context], dict[str, object]],
) -> AwaitBlock:
    def _start(ctx: Context) -> Event:
        args = args_fn(ctx)
        child_ctx = Context(vars=args)
        ser_args = ser_ctx(child_ctx)

        id_ = ctx.gen_key()

        return SpawnEvent(
            id=id_,
            program=program_name,
            name=program_name + "-" + id_,
            args=ser_args,
        )

    def _trigger(ctx: Context, notify: EventNotify) -> None:
        pass

    return await_block(line, _start, _trigger)


def program(body_blk: Block, source: str, name: str = "") -> ProgramBlock:
    return ProgramBlock(body=body_blk, source=source, name=name)
