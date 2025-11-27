from typing import cast

import pytest

from deepslate.tests.test_utils import (
    IsolateTestStep,
    IsolateTestCase,
    run_isolate_test,
)
from deepslate.blocks import (
    program,
    body,
    sync,
    ret,
    if_,
    goto,
    body_labeled,
    sleep,
    await_block,
    TimerEvent,
    TimerEventNotify,
)
from deepslate.errors import DSError


@pytest.mark.parametrize(
    "test_case",
    [
        IsolateTestCase(
            name="basic steps",
            prog=program(
                body(
                    sync(lambda ctx: ctx.set_var("x", 1)),
                    sync(lambda ctx: ctx.set_var("y", 2)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=True, want_pc=2, want_vars={"x": 1, "y": 2}),
            ],
        ),
        IsolateTestCase(
            name="branch taken",
            prog=program(
                body(
                    sync(lambda ctx: ctx.set_var("flag", True)),
                    if_(
                        lambda ctx: ctx.get_var("flag"),
                        body(sync(lambda ctx: ctx.set_var("result", "yes"))),
                        body(sync(lambda ctx: ctx.set_var("result", "no"))),
                    ),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=False, want_pc=2, want_events=0),
                IsolateTestStep(
                    want_done=False,
                    want_pc=3,
                    want_events=0,
                    want_vars={"result": "yes"},
                ),
                IsolateTestStep(want_done=True, want_pc=5, want_events=0),
            ],
        ),
        IsolateTestCase(
            name="branch not taken",
            prog=program(
                body(
                    sync(lambda ctx: ctx.set_var("flag", False)),
                    if_(
                        lambda ctx: ctx.get_var("flag"),
                        body(sync(lambda ctx: ctx.set_var("result", "yes"))),
                        body(sync(lambda ctx: ctx.set_var("result", "no"))),
                    ),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=False, want_pc=4, want_events=0),
                IsolateTestStep(
                    want_done=True, want_pc=5, want_events=0, want_vars={"result": "no"}
                ),
            ],
        ),
        IsolateTestCase(
            name="jump forward",
            prog=program(
                body(
                    goto("end"),
                    sync(lambda ctx: ctx.set_var("skipped", True)),
                    body_labeled("end", sync(lambda ctx: ctx.set_var("done", True))),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=2, want_events=0),
                IsolateTestStep(
                    want_done=True,
                    want_pc=3,
                    want_events=0,
                    want_vars={"done": True},
                ),
            ],
        ),
        IsolateTestCase(
            name="jump backward",
            prog=program(
                body(
                    body_labeled(
                        "loop",
                        sync(lambda ctx: ctx.set_var("x", 1)),
                        goto("loop"),
                    )
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=False, want_pc=0, want_events=0),
                IsolateTestStep(
                    want_done=False, want_pc=1, want_events=0, want_vars={"x": 1}
                ),
            ],
        ),
        IsolateTestCase(
            name="exit",
            prog=program(
                body(
                    ret(lambda ctx: ctx.set_var("__return__", 42)),
                    sync(lambda ctx: ctx.set_var("unreachable", True)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(
                    want_done=False,
                    want_pc=1,
                    want_events=0,
                    want_vars={"__return__": 42},
                ),
                IsolateTestStep(want_done=False, want_pc=2, want_events=0),
                IsolateTestStep(want_done=True, want_pc=3),
            ],
        ),
        IsolateTestCase(
            name="await with notify",
            prog=program(
                body(
                    await_block(
                        lambda ctx: TimerEvent(id="timer1", expire=2000),
                        lambda ctx, notify: (
                            ctx.set_var("triggered", True)
                            if cast(TimerEventNotify, notify).err is None
                            else None
                        ),
                        0,
                    ),
                    sync(lambda ctx: ctx.set_var("done", True)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=0, want_events=1),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_done=True,
                    want_pc=2,
                    want_vars={"triggered": True, "done": True},
                ),
            ],
        ),
        IsolateTestCase(
            name="notify when not awaiting",
            prog=program(body(sync(lambda ctx: ctx.set_var("x", 1))), ""),
            steps=[
                IsolateTestStep(want_done=True, want_pc=1, want_events=0),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_err=True,
                    want_err_msg="isolate is done",
                ),
            ],
        ),
        IsolateTestCase(
            name="notify when done",
            prog=program(body(), ""),
            steps=[
                IsolateTestStep(want_done=True, want_pc=0, want_events=0),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_err=True,
                    want_err_msg="isolate is done",
                ),
            ],
        ),
        IsolateTestCase(
            name="await error",
            prog=program(
                body(
                    await_block(
                        lambda ctx: DSError("start failed"),
                        lambda ctx, notify: None,
                        0,
                    )
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_err=True, want_err_msg="unable to await"),
            ],
        ),
        IsolateTestCase(
            name="trigger error",
            prog=program(
                body(
                    await_block(
                        lambda ctx: TimerEvent(id="timer2", expire=1000),
                        lambda ctx, notify: (
                            DSError("trigger failed")
                            if cast(TimerEventNotify, notify).err is None
                            else None
                        ),
                        0,
                    )
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=0, want_events=1),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_err=True,
                    want_err_msg="unable to resolve notify",
                ),
            ],
        ),
        IsolateTestCase(
            name="complex workflow with sleep and goto",
            prog=program(
                body(
                    sync(lambda ctx: ctx.set_var("counter", 0)),
                    body_labeled(
                        "loop",
                        sleep(lambda ctx: 0.0001, 0),
                        sync(
                            lambda ctx: ctx.set_var(
                                "counter", ctx.get_var("counter") + 1
                            )
                        ),
                        goto("loop"),
                    ),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=False, want_pc=1, want_events=1),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_done=False,
                    want_pc=3,
                    want_events=0,
                    want_vars={"counter": 1},
                ),
                IsolateTestStep(want_done=False, want_pc=1, want_events=0),
                IsolateTestStep(want_done=False, want_pc=1, want_events=1),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=0, err=None),
                    want_done=False,
                    want_pc=3,
                    want_events=0,
                    want_vars={"counter": 2},
                ),
            ],
        ),
    ],
    ids=lambda tc: tc.name,
)
def test_isolate(test_case: IsolateTestCase) -> None:
    run_isolate_test(test_case)
