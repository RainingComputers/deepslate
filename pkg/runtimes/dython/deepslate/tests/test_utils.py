import time
from dataclasses import dataclass
from typing import Any, Optional

from deepslate.blocks import Context, EventNotify
from deepslate.isolate import Isolate
from deepslate.errors import IsolateError


class _TestContext:
    def __init__(self) -> None:
        self.vars: dict[str, Any] = {}

    def set_var(self, name: str, value: Any) -> None:
        self.vars[name] = value

    def get_var(self, name: str) -> Any:
        return self.vars.get(name)

    def gen_key(self) -> str:
        return str(time.time_ns())

    def millis_now(self) -> int:
        return int(time.time() * 1000)


def new_test_context() -> Context:
    return _TestContext()


@dataclass
class IsolateTestStep:
    notify: Optional[EventNotify] = None
    want_done: Optional[bool] = None
    want_pc: Optional[int] = None
    want_events: Optional[int] = None
    want_err: bool = False
    want_err_msg: str = ""
    want_vars: Optional[dict[str, Any]] = None


def assert_isolate_step(
    iso: Isolate,
    ctx: Any,
    step: IsolateTestStep,
    step_num: int,
) -> None:
    result = iso.run_step(step.notify)

    if step.want_err:
        assert isinstance(
            result, IsolateError
        ), f"step {step_num} expected error got nil"
        if step.want_err_msg:
            assert step.want_err_msg in result.message, (
                f"step {step_num} error message mismatch "
                f"got {result.message!r} want {step.want_err_msg!r} in message"
            )
        return

    err_value = result.message if isinstance(result, IsolateError) else result
    err_msg = f"step {step_num} unexpected error {err_value!r}"
    assert not isinstance(result, IsolateError), err_msg

    done, events = result

    if step.want_done is not None:
        assert (
            done == step.want_done
        ), f"step {step_num} done mismatch got {done} want {step.want_done}"

    if step.want_pc is not None:
        actual_pc = iso.get_pc()
        assert (
            actual_pc == step.want_pc
        ), f"step {step_num} pc mismatch got {actual_pc} want {step.want_pc}"

    if step.want_events is not None:
        actual_events_count = len(events) if events is not None else 0
        assert actual_events_count == step.want_events, (
            f"step {step_num} events count mismatch "
            f"got {actual_events_count} want {step.want_events}"
        )

    if step.want_vars is not None:
        for key, want_value in step.want_vars.items():
            actual_value = ctx.get_var(key)
            assert actual_value == want_value, (
                f"step {step_num} var {key} mismatch "
                f"got {actual_value!r} want {want_value!r}"
            )


def assert_isolate_steps(
    prog: Any,
    steps: list[IsolateTestStep],
) -> None:
    from deepslate.compiler import compile
    from deepslate.isolate import new_isolate

    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    for i, step in enumerate(steps):
        assert_isolate_step(iso, ctx, step, i)


@dataclass
class IsolateTestCase:
    name: str
    prog: Any
    steps: list[IsolateTestStep]


def run_isolate_test(test_case: IsolateTestCase) -> None:
    assert_isolate_steps(test_case.prog, test_case.steps)


@dataclass
class WantInstruction:
    type: str
    no: Optional[int] = None
    loc: Optional[int] = None
    start_len: Optional[int] = None
    trigger_len: Optional[int] = None


@dataclass
class CompilerTestCase:
    name: str
    prog: Any
    want_instrs: list[WantInstruction]


def run_compiler_test(test_case: CompilerTestCase) -> None:
    from deepslate.compiler import compile, Branch, Jump, Select

    got_instrs = compile(test_case.prog)

    assert len(got_instrs) == len(test_case.want_instrs), (
        "instructions count mismatch"
        f"got {len(got_instrs)} want {len(test_case.want_instrs)}"
    )

    for i, (got, want) in enumerate(zip(got_instrs, test_case.want_instrs)):
        got_type = type(got).__name__

        assert (
            got_type == want.type
        ), f"instruction {i} type mismatch got {got_type!r} want {want.type!r}"

        if isinstance(got, Jump):
            assert got.loc == want.loc, (
                f"instruction {i} jump location mismatch "
                f"got {got.loc} want {want.loc}"
            )

        if isinstance(got, Branch):
            assert (
                got.no == want.no
            ), f"instruction {i} branch no mismatch got {got.no} want {want.no}"

        if isinstance(got, Select):
            assert len(got.start) == want.start_len, (
                f"instruction {i} select start length mismatch "
                f"got {len(got.start)} want {want.start_len}"
            )
            assert len(got.trigger) == want.trigger_len, (
                f"instruction {i} select trigger length mismatch "
                f"got {len(got.trigger)} want {want.trigger_len}"
            )
