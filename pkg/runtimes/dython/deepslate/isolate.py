from deepslate.errors import IsolateError, DSError
from deepslate.blocks import Context, Event, EventNotify
from deepslate.compiler import (
    Instruction,
    Step,
    Branch,
    Select,
    Enter,
    Exit,
    Jump,
    Nop,
)


def _yields(payload: "list[Event] | Enter | None") -> bool:
    if payload is None:
        return False

    if isinstance(payload, Enter):
        return True

    return len(payload) > 0


class Isolate:
    def __init__(
        self,
        context: Context,
        instructions: list[Instruction],
        pc: int,
        tick: int,
    ):
        self._context = context
        self._pc = pc
        self._tick = tick
        self._instructions = instructions

    def get_pc(self) -> int:
        return self._pc

    def get_tick(self) -> int:
        return self._tick

    def get_line(self) -> int:
        return self._last_line()

    def get_context(self) -> Context:
        return self._context

    def _last_line(self) -> int:
        if self._pc >= len(self._instructions):
            return 0

        return self._instructions[self._pc].instr_line()

    def run(
        self, notify: EventNotify | None
    ) -> tuple[list[Event] | Enter | None, int] | tuple[IsolateError, int]:
        if notify is not None:
            notify_err = self._notify(notify)
            if notify_err is not None:
                return notify_err, self._last_line()

        done = False
        payload: list[Event] | Enter | None = None

        while True:
            result = self._step()
            if isinstance(result, IsolateError):
                return result, self._last_line()

            done, payload = result

            if done or _yields(payload):
                return payload, self._last_line()

    def run_step(
        self, notify: EventNotify | None
    ) -> tuple[bool, list[Event] | Enter | None] | tuple[IsolateError, int]:
        if notify is not None:
            err = self._notify(notify)
            if err is not None:
                return err, self._last_line()

        result = self._step()
        if isinstance(result, IsolateError):
            return result, self._last_line()

        return result

    def _step(
        self,
    ) -> tuple[bool, list[Event] | Enter | None] | IsolateError:
        try:
            result = self._step_maybe_panic()
            self._tick += 1
            return result
        except Exception as r:
            self._tick += 1
            return IsolateError(message=f"isolate panicked on step: {r}", error=r)

    def _notify(self, notify: EventNotify) -> IsolateError | None:
        try:
            return self._notify_maybe_panic(notify)
        except Exception as r:
            return IsolateError(message=f"isolate panicked on notify: {r}", error=r)

    def callee_notify(self, callee_ctx: Context) -> IsolateError | None:
        try:
            return self._callee_notify_maybe_panic(callee_ctx)
        except Exception as r:
            return IsolateError(
                message=f"isolate panicked on callee notify: {r}", error=r
            )

    def _step_maybe_panic(
        self,
    ) -> tuple[bool, list[Event] | Enter | None] | IsolateError:
        if self._pc >= len(self._instructions):
            return True, None

        def done() -> bool:
            return self._pc >= len(self._instructions)

        instr = self._instructions[self._pc]

        if isinstance(instr, Step):
            instr.stmt(self._context)
            self._pc += 1
            return done(), None

        elif isinstance(instr, Branch):
            cond = instr.pred(self._context)
            if cond:
                self._pc += 1
                return done(), None

            self._pc = instr.no
            return done(), None

        elif isinstance(instr, Select):
            events: list[Event] = []

            for start in instr.start:
                result = start(self._context)
                if isinstance(result, DSError):
                    return IsolateError(message="unable to await", error=result)
                event = result

                events.append(event)

            return done(), events

        elif isinstance(instr, Enter):
            return done(), instr

        elif isinstance(instr, Exit):
            self._pc = len(self._instructions)
            return True, None

        elif isinstance(instr, Jump):
            self._pc = instr.loc
            return done(), None

        elif isinstance(instr, Nop):
            self._pc += 1
            return done(), None

        return IsolateError(message="unknown Instruction", error=None)

    def _notify_maybe_panic(self, notify: EventNotify) -> IsolateError | None:
        if self._pc >= len(self._instructions):
            return IsolateError(message="isolate is done", error=None)

        instr = self._instructions[self._pc]
        if not isinstance(instr, Select):
            return IsolateError(message="not awaiting any events", error=None)

        err = instr.trigger[notify.index()](self._context, notify)
        if err is not None:
            return IsolateError(message="unable to resolve notify", error=err)

        self._pc += 1
        return None

    def _callee_notify_maybe_panic(self, callee_ctx: Context) -> IsolateError | None:
        if self._pc >= len(self._instructions):
            return IsolateError(message="isolate is done", error=None)

        instr = self._instructions[self._pc]
        if not isinstance(instr, Enter):
            return IsolateError(message="not awaiting a call", error=None)

        instr.callee_done(self._context, callee_ctx)

        self._pc += 1
        return None


def new_isolate(
    ctx: Context, instructions: list[Instruction], pc: int, tick: int
) -> Isolate:
    return Isolate(context=ctx, instructions=instructions, pc=pc, tick=tick)
