import pytest

from deepslate.tests.test_utils import (
    WantInstruction,
    CompilerTestCase,
    run_compiler_test,
)
from deepslate.blocks import (
    program,
    body,
    body_labeled,
    sync,
    ret,
    pass_block,
    if_,
    await_block,
    goto,
    TimerEvent,
)


@pytest.mark.parametrize(
    "test_case",
    [
        CompilerTestCase(
            name="empty program",
            prog=program(body(), ""),
            want_instrs=[],
        ),
        CompilerTestCase(
            name="multiple sync blocks",
            prog=program(
                body(
                    sync(lambda ctx: None),
                    sync(lambda ctx: None),
                    sync(lambda ctx: None),
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Step"),
                WantInstruction(type="Step"),
            ],
        ),
        CompilerTestCase(
            name="ret block",
            prog=program(body(ret(lambda ctx: None)), ""),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Exit"),
            ],
        ),
        CompilerTestCase(
            name="pass block",
            prog=program(body(pass_block()), ""),
            want_instrs=[
                WantInstruction(type="Nop"),
            ],
        ),
        CompilerTestCase(
            name="if block without else",
            prog=program(
                body(
                    if_(
                        lambda ctx: True,
                        body(sync(lambda ctx: None)),
                        body(pass_block()),
                    )
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Branch", no=3),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=4),
                WantInstruction(type="Nop"),
            ],
        ),
        CompilerTestCase(
            name="if block with else",
            prog=program(
                body(
                    if_(
                        lambda ctx: True,
                        body(sync(lambda ctx: None)),
                        body(sync(lambda ctx: None)),
                    )
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Branch", no=3),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=4),
                WantInstruction(type="Step"),
            ],
        ),
        CompilerTestCase(
            name="nested if blocks",
            prog=program(
                body(
                    if_(
                        lambda ctx: True,
                        body(
                            if_(
                                lambda ctx: False,
                                body(sync(lambda ctx: None)),
                                body(sync(lambda ctx: None)),
                            )
                        ),
                        body(pass_block()),
                    )
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Branch", no=6),
                WantInstruction(type="Branch", no=4),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=5),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=7),
                WantInstruction(type="Nop"),
            ],
        ),
        CompilerTestCase(
            name="await block",
            prog=program(
                body(
                    await_block(
                        lambda ctx: TimerEvent(id="test", expire=0),
                        lambda ctx, notify: None,
                        0,
                    )
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Select", start_len=1, trigger_len=1),
            ],
        ),
        CompilerTestCase(
            name="labeled block with goto",
            prog=program(
                body(
                    body_labeled(
                        "loop",
                        sync(lambda ctx: None),
                        goto("loop"),
                    )
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=0),
            ],
        ),
        CompilerTestCase(
            name="labeled block with forward goto",
            prog=program(
                body(
                    goto("end"),
                    sync(lambda ctx: None),
                    body_labeled(
                        "end",
                        sync(lambda ctx: None),
                    ),
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Jump", loc=2),
                WantInstruction(type="Step"),
                WantInstruction(type="Step"),
            ],
        ),
        CompilerTestCase(
            name="multiple labels",
            prog=program(
                body(
                    body_labeled("start", sync(lambda ctx: None)),
                    body_labeled("middle", sync(lambda ctx: None)),
                    body_labeled("end", sync(lambda ctx: None)),
                    goto("start"),
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Step"),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=0),
            ],
        ),
        CompilerTestCase(
            name="nested if with goto and labels",
            prog=program(
                body(
                    body_labeled("start", sync(lambda ctx: None)),
                    if_(
                        lambda ctx: True,
                        body(
                            if_(
                                lambda ctx: True,
                                body(
                                    sync(lambda ctx: None),
                                    goto("increment"),
                                ),
                                body(
                                    if_(
                                        lambda ctx: True,
                                        body(
                                            sync(lambda ctx: None),
                                            goto("increment"),
                                        ),
                                        body(
                                            sync(lambda ctx: None),
                                            goto("increment"),
                                        ),
                                    )
                                ),
                            )
                        ),
                        body(goto("end")),
                    ),
                    body_labeled("increment", sync(lambda ctx: None), goto("start")),
                    body_labeled("end", ret(lambda ctx: None)),
                ),
                "",
            ),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Branch", no=13),
                WantInstruction(type="Branch", no=6),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=14),
                WantInstruction(type="Jump", loc=12),
                WantInstruction(type="Branch", no=10),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=14),
                WantInstruction(type="Jump", loc=12),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=14),
                WantInstruction(type="Jump", loc=14),
                WantInstruction(type="Jump", loc=16),
                WantInstruction(type="Step"),
                WantInstruction(type="Jump", loc=0),
                WantInstruction(type="Step"),
                WantInstruction(type="Exit"),
            ],
        ),
    ],
    ids=lambda tc: tc.name,
)
def test_compiler(test_case: CompilerTestCase) -> None:
    run_compiler_test(test_case)
