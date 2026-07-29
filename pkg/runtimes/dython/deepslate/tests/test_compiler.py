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
    pass_,
    if_,
    await_block,
    goto,
)
from deepslate.types import TimerEvent


@pytest.mark.parametrize(
    "test_case",
    [
        CompilerTestCase(
            name="empty program",
            prog=program(body(0), ""),
            want_instrs=[],
        ),
        CompilerTestCase(
            name="multiple sync blocks",
            prog=program(
                body(
                    0,
                    sync(1, lambda ctx: None),
                    sync(2, lambda ctx: None),
                    sync(3, lambda ctx: None),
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
            prog=program(body(0, ret(1, lambda ctx: None)), ""),
            want_instrs=[
                WantInstruction(type="Step"),
                WantInstruction(type="Exit"),
            ],
        ),
        CompilerTestCase(
            name="pass block",
            prog=program(body(0, pass_(1)), ""),
            want_instrs=[
                WantInstruction(type="Nop"),
            ],
        ),
        CompilerTestCase(
            name="if block without else",
            prog=program(
                body(
                    0,
                    if_(
                        1,
                        lambda ctx: True,
                        body(2, sync(3, lambda ctx: None)),
                        body(4, pass_(5)),
                    ),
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
                    0,
                    if_(
                        1,
                        lambda ctx: True,
                        body(2, sync(3, lambda ctx: None)),
                        body(4, sync(5, lambda ctx: None)),
                    ),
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
                    0,
                    if_(
                        1,
                        lambda ctx: True,
                        body(
                            2,
                            if_(
                                3,
                                lambda ctx: False,
                                body(4, sync(5, lambda ctx: None)),
                                body(6, sync(7, lambda ctx: None)),
                            ),
                        ),
                        body(8, pass_(9)),
                    ),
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
                    0,
                    await_block(
                        1,
                        [
                            (
                                lambda ctx: TimerEvent(id="test", expire=0),
                                lambda ctx, notify: None,
                            )
                        ],
                    ),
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
                    0,
                    body_labeled(
                        1,
                        "loop",
                        sync(2, lambda ctx: None),
                        goto(3, "loop"),
                    ),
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
                    0,
                    goto(1, "end"),
                    sync(2, lambda ctx: None),
                    body_labeled(
                        3,
                        "end",
                        sync(4, lambda ctx: None),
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
                    0,
                    body_labeled(1, "start", sync(2, lambda ctx: None)),
                    body_labeled(3, "middle", sync(4, lambda ctx: None)),
                    body_labeled(5, "end", sync(6, lambda ctx: None)),
                    goto(7, "start"),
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
                    0,
                    body_labeled(1, "start", sync(2, lambda ctx: None)),
                    if_(
                        3,
                        lambda ctx: True,
                        body(
                            4,
                            if_(
                                5,
                                lambda ctx: True,
                                body(
                                    6,
                                    sync(7, lambda ctx: None),
                                    goto(8, "increment"),
                                ),
                                body(
                                    9,
                                    if_(
                                        10,
                                        lambda ctx: True,
                                        body(
                                            11,
                                            sync(12, lambda ctx: None),
                                            goto(13, "increment"),
                                        ),
                                        body(
                                            14,
                                            sync(15, lambda ctx: None),
                                            goto(16, "increment"),
                                        ),
                                    ),
                                ),
                            ),
                        ),
                        body(17, goto(18, "end")),
                    ),
                    body_labeled(
                        19, "increment", sync(20, lambda ctx: None), goto(21, "start")
                    ),
                    body_labeled(22, "end", ret(23, lambda ctx: None)),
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
