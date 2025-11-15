from deepslate.tests.test_utils import new_test_context
from deepslate.blocks import (
    program,
    body,
    sync,
    ret,
    if_block,
    goto,
    body_labeled,
    sleep,
    TimerEventNotify,
)
from deepslate.compiler import compile
from deepslate.isolate import new_isolate
from deepslate.errors import IsolateError


def test_basic_steps() -> None:
    prog = program(
        body(
            sync(lambda ctx: ctx.set_var("x", 1)),
            sync(lambda ctx: ctx.set_var("y", 2)),
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert iso.get_pc() == 1
    assert ctx.get_var("x") == 1

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert done
    assert events is None
    assert iso.get_pc() == 2
    assert ctx.get_var("y") == 2


def test_branch_taken() -> None:
    prog = program(
        body(
            if_block(
                lambda ctx: True,
                body(sync(lambda ctx: ctx.set_var("taken", True))),
                body(sync(lambda ctx: ctx.set_var("taken", False))),
            )
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert iso.get_pc() == 1

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert iso.get_pc() == 2
    assert ctx.get_var("taken") is True

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert done
    assert events is None


def test_branch_not_taken() -> None:
    prog = program(
        body(
            if_block(
                lambda ctx: False,
                body(sync(lambda ctx: ctx.set_var("taken", True))),
                body(sync(lambda ctx: ctx.set_var("taken", False))),
            )
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert iso.get_pc() == 3

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert done
    assert events is None
    assert ctx.get_var("taken") is False


def test_jump_forward() -> None:
    prog = program(
        body(
            goto("end"),
            sync(lambda ctx: ctx.set_var("skipped", True)),
            body_labeled("end", sync(lambda ctx: ctx.set_var("reached", True))),
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert iso.get_pc() == 2

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert done
    assert events is None
    assert ctx.get_var("reached") is True
    assert ctx.get_var("skipped") is None


def test_jump_backward() -> None:
    prog = program(
        body(
            body_labeled(
                "loop",
                sync(
                    lambda ctx: ctx.set_var(
                        "count", ctx.get_var("count") + 1 if ctx.get_var("count") else 1
                    )
                ),
                if_block(
                    lambda ctx: ctx.get_var("count") < 3,
                    body(goto("loop")),
                    body(),
                ),
            )
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    done = False
    for _ in range(10):
        result = iso.run_step(None)
        assert not isinstance(result, IsolateError)
        done, events = result
        if done:
            break
        assert events is None

    assert done
    assert ctx.get_var("count") == 3


def test_exit() -> None:
    prog = program(body(ret(lambda ctx: ctx.set_var("done", True))))
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is None
    assert ctx.get_var("done") is True

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert done
    assert events is None


def test_run_completes() -> None:
    prog = program(
        body(
            sync(lambda ctx: ctx.set_var("x", 1)),
            sync(lambda ctx: ctx.set_var("y", 2)),
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run(None)
    assert not isinstance(result, IsolateError)
    assert result is None
    assert ctx.get_var("x") == 1
    assert ctx.get_var("y") == 2


def test_notify_when_not_awaiting() -> None:
    prog = program(body(sync(lambda ctx: ctx.set_var("x", 1))))
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(TimerEventNotify(targ=0, idx=0, err=""))
    assert isinstance(result, IsolateError)
    assert "not awaiting" in result.message


def test_notify_when_done() -> None:
    prog = program(body(sync(lambda ctx: ctx.set_var("x", 1))))
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    run_result = iso.run(None)
    assert not isinstance(run_result, IsolateError)
    assert run_result is None

    step_result = iso.run_step(TimerEventNotify(targ=0, idx=0, err=""))
    assert isinstance(step_result, IsolateError)
    assert "is done" in step_result.message


def test_await_with_sleep() -> None:
    prog = program(body(sleep(lambda ctx: 0.001)))
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is not None
    assert len(events) == 1


def test_trigger_error() -> None:

    prog = program(body(sleep(lambda ctx: 0.001)))
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run_step(None)
    assert not isinstance(result, IsolateError)
    done, events = result
    assert not done
    assert events is not None

    notify = TimerEventNotify(targ=0, idx=0, err="timer failed")
    result = iso.run_step(notify)
    assert isinstance(result, IsolateError)
    assert "unable to resolve notify" in result.message


def test_complex_workflow() -> None:
    prog = program(
        body(
            body_labeled(
                "start",
                sync(lambda ctx: ctx.set_var("count", 0)),
            ),
            body_labeled(
                "loop",
                sync(lambda ctx: ctx.set_var("count", ctx.get_var("count") + 1)),
                if_block(
                    lambda ctx: ctx.get_var("count") < 3,
                    body(goto("loop")),
                    body(),
                ),
            ),
            sync(lambda ctx: ctx.set_var("done", True)),
        )
    )
    instrs = compile(prog)
    ctx = new_test_context()
    iso = new_isolate(ctx, instrs, 0, 0)

    result = iso.run(None)
    assert not isinstance(result, IsolateError)
    assert result is None
    assert ctx.get_var("count") == 3
    assert ctx.get_var("done") is True
