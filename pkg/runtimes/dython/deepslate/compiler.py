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
    CallBlock,
    ProgramBlock,
    Context,
    StartFunc,
    TriggerFunc,
    CalleeDoneTriggerFunc,
)


class Instruction(Protocol):
    def instr_line(self) -> int: ...


@dataclass
class Step:
    stmt: Callable[[Context], None]
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Branch:
    pred: Callable[[Context], bool]
    no: int
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Select:
    start: list[StartFunc]
    trigger: list[TriggerFunc]
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Enter:
    label: str
    program: str
    args: Callable[[Context], dict[str, object]]
    callee_done: CalleeDoneTriggerFunc
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Exit:
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Jump:
    loc: int
    line: int

    def instr_line(self) -> int:
        return self.line


@dataclass
class Nop:
    line: int

    def instr_line(self) -> int:
        return self.line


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
        starts = [f.start for f in blk.futs]
        triggers = [f.trigger for f in blk.futs]

        ctx.instructions.append(
            Select(
                start=starts,
                trigger=triggers,
                line=blk.line,
            )
        )

    elif isinstance(blk, CallBlock):
        ctx.instructions.append(
            Enter(
                label=blk.label,
                program=blk.program,
                args=blk.args,
                callee_done=blk.callee_done,
                line=blk.line,
            )
        )

    elif isinstance(blk, SyncBlock):
        ctx.instructions.append(Step(stmt=blk.stmt, line=blk.line))

    elif isinstance(blk, RetBlock):
        ctx.instructions.append(Step(stmt=blk.stmt, line=blk.line))
        ctx.instructions.append(Exit(line=blk.line))

    elif isinstance(blk, IfBlock):
        branch_idx = len(ctx.instructions)
        ctx.instructions.append(Nop(line=blk.line))

        _compile_block(ctx, blk.yes)

        jump_idx = len(ctx.instructions)
        ctx.instructions.append(Nop(line=blk.line))

        no_idx = len(ctx.instructions)
        _compile_block(ctx, blk.no)
        end_idx = len(ctx.instructions)

        ctx.instructions[branch_idx] = Branch(pred=blk.expr, no=no_idx, line=blk.line)
        ctx.instructions[jump_idx] = Jump(loc=end_idx, line=blk.line)

    elif isinstance(blk, PassBlock):
        ctx.instructions.append(Nop(line=blk.line))

    elif isinstance(blk, GotoBlock):
        jump_idx = len(ctx.instructions)
        ctx.jumps[jump_idx] = blk.name
        ctx.instructions.append(Jump(loc=-1, line=blk.line))


def _patch_jumps(ctx: _CompileContext) -> None:
    for idx, label in ctx.jumps.items():
        jump = ctx.instructions[idx]
        ctx.instructions[idx] = Jump(loc=ctx.labels[label], line=jump.instr_line())
