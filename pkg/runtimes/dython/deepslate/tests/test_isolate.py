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
    await_block,
    call,
)
from deepslate.types import (
    TimerEvent,
    TimerEventNotify,
    HttpListenEvent,
    HttpListenEventNotify,
)
from deepslate.prelude import sleep_impl
from deepslate.errors import DSError


@pytest.mark.parametrize(
    "test_case",
    [
        IsolateTestCase(
            name="basic steps",
            prog=program(
                body(
                    0,
                    sync(1, lambda ctx: ctx.set_var("x", 1)),
                    sync(2, lambda ctx: ctx.set_var("y", 2)),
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
                    0,
                    sync(1, lambda ctx: ctx.set_var("flag", True)),
                    if_(
                        2,
                        lambda ctx: ctx.get_var("flag"),
                        body(3, sync(4, lambda ctx: ctx.set_var("result", "yes"))),
                        body(5, sync(6, lambda ctx: ctx.set_var("result", "no"))),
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
                    0,
                    sync(1, lambda ctx: ctx.set_var("flag", False)),
                    if_(
                        2,
                        lambda ctx: ctx.get_var("flag"),
                        body(3, sync(4, lambda ctx: ctx.set_var("result", "yes"))),
                        body(5, sync(6, lambda ctx: ctx.set_var("result", "no"))),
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
                    0,
                    goto(1, "end"),
                    sync(2, lambda ctx: ctx.set_var("skipped", True)),
                    body_labeled(
                        3, "end", sync(4, lambda ctx: ctx.set_var("done", True))
                    ),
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
                    0,
                    body_labeled(
                        1,
                        "loop",
                        sync(2, lambda ctx: ctx.set_var("x", 1)),
                        goto(3, "loop"),
                    ),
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
                    0,
                    ret(1, lambda ctx: ctx.set_var("__return__", 42)),
                    sync(2, lambda ctx: ctx.set_var("unreachable", True)),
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
                IsolateTestStep(want_done=True, want_pc=3),
            ],
        ),
        IsolateTestCase(
            name="await with notify",
            prog=program(
                body(
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: TimerEvent(id="timer1", expire=2000),
                                lambda ctx, notify: (
                                    ctx.set_var("triggered", True)
                                    if cast(TimerEventNotify, notify).err is None
                                    else None
                                ),
                            )
                        ],
                    ),
                    sync(2, lambda ctx: ctx.set_var("done", True)),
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
            name="await all first future fires",
            prog=program(
                body(
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: HttpListenEvent(method="POST", url="/listen"),
                                lambda ctx, notify: (
                                    ctx.set_var(
                                        "result",
                                        cast(
                                            HttpListenEventNotify, notify
                                        ).response.decode(),
                                    )
                                    if isinstance(notify, HttpListenEventNotify)
                                    else None
                                ),
                            ),
                            (
                                lambda ctx: TimerEvent(id="listen-timeout", expire=5000),
                                lambda ctx, notify: ctx.set_var("result", "timeout"),
                            ),
                        ],
                    ),
                    sync(2, lambda ctx: ctx.set_var("after", True)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=0, want_events=2),
                IsolateTestStep(
                    notify=HttpListenEventNotify(
                        targ=0, idx=0, response=b"hello", err=None
                    ),
                    want_done=True,
                    want_pc=2,
                    want_events=0,
                    want_vars={"result": "hello", "after": True},
                ),
            ],
        ),
        IsolateTestCase(
            name="await all second future fires zero residue",
            prog=program(
                body(
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: HttpListenEvent(method="POST", url="/listen"),
                                lambda ctx, notify: (
                                    ctx.set_var(
                                        "result",
                                        cast(
                                            HttpListenEventNotify, notify
                                        ).response.decode(),
                                    )
                                    if isinstance(notify, HttpListenEventNotify)
                                    else None
                                ),
                            ),
                            (
                                lambda ctx: TimerEvent(id="listen-timeout", expire=5000),
                                lambda ctx, notify: (
                                    ctx.set_var("result", "timeout")
                                    if isinstance(notify, TimerEventNotify)
                                    else None
                                ),
                            ),
                        ],
                    ),
                    sync(2, lambda ctx: ctx.set_var("after", True)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(want_done=False, want_pc=0, want_events=2),
                IsolateTestStep(
                    notify=TimerEventNotify(targ=0, idx=1, err=None),
                    want_done=True,
                    want_pc=2,
                    want_events=0,
                    want_vars={"result": "timeout", "after": True},
                ),
            ],
        ),
        IsolateTestCase(
            name="call does not advance pc",
            prog=program(
                body(
                    0,
                    call(
                        1,
                        "callee",
                        "callee",
                        lambda ctx: {"a": 1},
                        [
                            lambda ctx, callee_ctx: ctx.set_var("returned", True),
                        ],
                    ),
                    sync(2, lambda ctx: ctx.set_var("after", True)),
                ),
                "",
            ),
            steps=[
                IsolateTestStep(
                    want_done=False, want_pc=0, want_events=0, want_enter=True
                ),
                IsolateTestStep(
                    want_done=False, want_pc=0, want_events=0, want_enter=True
                ),
            ],
        ),
        IsolateTestCase(
            name="notify when not awaiting",
            prog=program(body(0, sync(1, lambda ctx: ctx.set_var("x", 1))), ""),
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
            prog=program(body(0), ""),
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
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: DSError("start failed"),
                                lambda ctx, notify: None,
                            )
                        ],
                    ),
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
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: TimerEvent(id="timer2", expire=1000),
                                lambda ctx, notify: (
                                    DSError("trigger failed")
                                    if cast(TimerEventNotify, notify).err is None
                                    else None
                                ),
                            )
                        ],
                    ),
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
                    0,
                    sync(1, lambda ctx: ctx.set_var("counter", 0)),
                    body_labeled(
                        2,
                        "loop",
                        sleep_impl(3, lambda ctx: 0.0001),
                        sync(
                            4,
                            lambda ctx: ctx.set_var(
                                "counter", ctx.get_var("counter") + 1
                            ),
                        ),
                        goto(5, "loop"),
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
