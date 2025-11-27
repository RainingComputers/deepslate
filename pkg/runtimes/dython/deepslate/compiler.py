from typing import Protocol, Callable
from dataclasses import dataclass, field

from deepslate.blocks import (
    Block,
    BodyBlock,
    BodyLabeledBlock,
    AwaitBlock,
    SyncBlock,
    RetBlock,
    IfBlock,
    PassBlock,
    GotoBlock,
    ProgramBlock,
    Context,
    StartFunc,
    TriggerFunc,
)


class Instruction(Protocol):
    def is_instr(self) -> None:
        ...


@dataclass
class Step:
    stmt: Callable[[Context], None]

    def is_instr(self) -> None:
        pass


@dataclass
class Branch:
    pred: Callable[[Context], bool]
    no: int

    def is_instr(self) -> None:
        pass


@dataclass
class Select:
    start: list[StartFunc]
    trigger: list[TriggerFunc]
    line: int

    def is_instr(self) -> None:
        pass


@dataclass
class Exit:
    def is_instr(self) -> None:
        pass


@dataclass
class Jump:
    loc: int

    def is_instr(self) -> None:
        pass


@dataclass
class Nop:
    def is_instr(self) -> None:
        pass


@dataclass
class _CompileContext:
    instructions: list[Instruction] = field(default_factory=list)
    labels: dict[str, int] = field(default_factory=dict)
    jumps: dict[int, str] = field(default_factory=dict)


def compile(prog: ProgramBlock) -> list[Instruction]:
    ctx = _CompileContext()

    _compile_block(ctx, prog.body)
    _patch_jumps(ctx)

    return ctx.instructions


def _compile_block(ctx: _CompileContext, blk: Block) -> None:
    if isinstance(blk, BodyBlock):
        for stmt in blk.stmts:
            _compile_block(ctx, stmt)

    elif isinstance(blk, BodyLabeledBlock):
        ctx.labels[blk.label] = len(ctx.instructions)
        for stmt in blk.stmts:
            _compile_block(ctx, stmt)

    elif isinstance(blk, AwaitBlock):
        ctx.instructions.append(
            Select(
                start=[blk.fut.start],
                trigger=[blk.fut.trigger],
                line=blk.line,
            )
        )

    elif isinstance(blk, SyncBlock):
        ctx.instructions.append(Step(stmt=blk.stmt))

    elif isinstance(blk, RetBlock):
        ctx.instructions.append(Step(stmt=blk.stmt))
        ctx.instructions.append(Exit())

    elif isinstance(blk, IfBlock):
        branch_idx = len(ctx.instructions)
        ctx.instructions.append(Nop())

        _compile_block(ctx, blk.yes)

        jump_idx = len(ctx.instructions)
        ctx.instructions.append(Nop())

        no_idx = len(ctx.instructions)
        _compile_block(ctx, blk.no)
        end_idx = len(ctx.instructions)

        ctx.instructions[branch_idx] = Branch(pred=blk.expr, no=no_idx)
        ctx.instructions[jump_idx] = Jump(loc=end_idx)

    elif isinstance(blk, PassBlock):
        ctx.instructions.append(Nop())

    elif isinstance(blk, GotoBlock):
        jump_idx = len(ctx.instructions)
        ctx.jumps[jump_idx] = blk.name
        ctx.instructions.append(Jump(loc=-1))


def _patch_jumps(ctx: _CompileContext) -> None:
    for idx, label in ctx.jumps.items():
        ctx.instructions[idx] = Jump(loc=ctx.labels[label])
