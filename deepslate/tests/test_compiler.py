from deepslate.blocks import (
    program,
    body,
    body_labeled,
    sync,
    ret,
    pass_block,
    if_block,
    await_block,
    goto,
    TimerEvent,
)
from deepslate.compiler import compile, Step, Exit, Nop, Branch, Jump, Select


def test_empty_program() -> None:
    prog = program(body())
    instrs = compile(prog)
    assert len(instrs) == 0


def test_multiple_sync_blocks() -> None:
    prog = program(
        body(
            sync(lambda ctx: None),
            sync(lambda ctx: None),
            sync(lambda ctx: None),
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 3
    assert all(isinstance(i, Step) for i in instrs)


def test_ret_block() -> None:
    prog = program(body(ret(lambda ctx: None)))
    instrs = compile(prog)
    assert len(instrs) == 2
    assert isinstance(instrs[0], Step)
    assert isinstance(instrs[1], Exit)


def test_pass_block() -> None:
    prog = program(body(pass_block()))
    instrs = compile(prog)
    assert len(instrs) == 1
    assert isinstance(instrs[0], Nop)


def test_if_block_without_else() -> None:
    prog = program(
        body(
            if_block(
                lambda ctx: True,
                body(sync(lambda ctx: None)),
                body(pass_block()),
            )
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 4
    assert isinstance(instrs[0], Branch)
    assert instrs[0].no == 3
    assert isinstance(instrs[1], Step)
    assert isinstance(instrs[2], Jump)
    assert instrs[2].loc == 4
    assert isinstance(instrs[3], Nop)


def test_if_block_with_else() -> None:
    prog = program(
        body(
            if_block(
                lambda ctx: True,
                body(sync(lambda ctx: None)),
                body(sync(lambda ctx: None)),
            )
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 4
    assert isinstance(instrs[0], Branch)
    assert instrs[0].no == 3
    assert isinstance(instrs[1], Step)
    assert isinstance(instrs[2], Jump)
    assert instrs[2].loc == 4
    assert isinstance(instrs[3], Step)


def test_nested_if_blocks() -> None:
    prog = program(
        body(
            if_block(
                lambda ctx: True,
                body(
                    if_block(
                        lambda ctx: False,
                        body(sync(lambda ctx: None)),
                        body(sync(lambda ctx: None)),
                    )
                ),
                body(pass_block()),
            )
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 7
    assert isinstance(instrs[0], Branch)
    assert instrs[0].no == 6
    assert isinstance(instrs[1], Branch)
    assert instrs[1].no == 4
    assert isinstance(instrs[2], Step)
    assert isinstance(instrs[3], Jump)
    assert instrs[3].loc == 5
    assert isinstance(instrs[4], Step)
    assert isinstance(instrs[5], Jump)
    assert instrs[5].loc == 7
    assert isinstance(instrs[6], Nop)


def test_await_block() -> None:
    prog = program(
        body(
            await_block(
                lambda ctx: (TimerEvent(id="test", expire=0), None),
                lambda ctx, notify: None,
            )
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 1
    assert isinstance(instrs[0], Select)
    assert len(instrs[0].start) == 1
    assert len(instrs[0].trigger) == 1


def test_labeled_block_with_goto() -> None:
    prog = program(
        body(
            body_labeled(
                "loop",
                sync(lambda ctx: None),
                goto("loop"),
            )
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 2
    assert isinstance(instrs[0], Step)
    assert isinstance(instrs[1], Jump)
    assert instrs[1].loc == 0


def test_labeled_block_with_forward_goto() -> None:
    prog = program(
        body(
            goto("end"),
            sync(lambda ctx: None),
            body_labeled(
                "end",
                sync(lambda ctx: None),
            ),
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 3
    assert isinstance(instrs[0], Jump)
    assert instrs[0].loc == 2
    assert isinstance(instrs[1], Step)
    assert isinstance(instrs[2], Step)


def test_multiple_labels() -> None:
    prog = program(
        body(
            body_labeled("start", sync(lambda ctx: None)),
            body_labeled("middle", sync(lambda ctx: None)),
            body_labeled("end", sync(lambda ctx: None)),
            goto("start"),
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 4
    assert isinstance(instrs[0], Step)
    assert isinstance(instrs[1], Step)
    assert isinstance(instrs[2], Step)
    assert isinstance(instrs[3], Jump)
    assert instrs[3].loc == 0


def test_nested_if_with_goto_and_labels() -> None:
    prog = program(
        body(
            body_labeled("start", sync(lambda ctx: None)),
            if_block(
                lambda ctx: True,
                body(
                    if_block(
                        lambda ctx: True,
                        body(
                            sync(lambda ctx: None),
                            goto("increment"),
                        ),
                        body(
                            if_block(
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
        )
    )
    instrs = compile(prog)
    assert len(instrs) == 18
    assert isinstance(instrs[0], Step)
    assert isinstance(instrs[1], Branch)
    assert instrs[1].no == 13
    assert isinstance(instrs[2], Branch)
    assert instrs[2].no == 6
    assert isinstance(instrs[3], Step)
    assert isinstance(instrs[4], Jump)
    assert instrs[4].loc == 14
    assert isinstance(instrs[5], Jump)
    assert instrs[5].loc == 12
    assert isinstance(instrs[6], Branch)
    assert instrs[6].no == 10
    assert isinstance(instrs[7], Step)
    assert isinstance(instrs[8], Jump)
    assert instrs[8].loc == 14
    assert isinstance(instrs[9], Jump)
    assert instrs[9].loc == 12
    assert isinstance(instrs[10], Step)
    assert isinstance(instrs[11], Jump)
    assert instrs[11].loc == 14
    assert isinstance(instrs[12], Jump)
    assert instrs[12].loc == 14
    assert isinstance(instrs[13], Jump)
    assert instrs[13].loc == 16
    assert isinstance(instrs[14], Step)
    assert isinstance(instrs[15], Jump)
    assert instrs[15].loc == 0
    assert isinstance(instrs[16], Step)
    assert isinstance(instrs[17], Exit)
