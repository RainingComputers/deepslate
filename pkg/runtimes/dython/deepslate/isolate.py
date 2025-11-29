from deepslate.errors import IsolateError, DSError
from deepslate.blocks import Context, Event, EventNotify
from deepslate.compiler import Instruction, Step, Branch, Select, Exit, Jump, Nop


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

    def get_context(self) -> Context:
        return self._context

    def _last_line(self) -> int:
        if self._pc >= len(self._instructions):
            return 0

        instr = self._instructions[self._pc]

        if isinstance(instr, Step):
            return instr.line
        elif isinstance(instr, Branch):
            return instr.line
        elif isinstance(instr, Select):
            return instr.line
        elif isinstance(instr, Exit):
            return instr.line
        elif isinstance(instr, Jump):
            return instr.line
        elif isinstance(instr, Nop):
            return instr.line

        return 0

    def run(
        self, notify: EventNotify | None
    ) -> tuple[list[Event] | None, int] | tuple[IsolateError, int]:
        if notify is not None:
            notify_err = self._notify(notify)
            if notify_err is not None:
                return notify_err, self._last_line()

        done = False
        pending: list[Event] | None = None

        while True:
            result = self._step()
            if isinstance(result, IsolateError):
                return result, self._last_line()
            done, pending = result

            if done or (pending is not None and len(pending) > 0):
                return pending, self._last_line()

    def run_step(
        self, notify: EventNotify | None
    ) -> tuple[bool, list[Event] | None] | tuple[IsolateError, int]:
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
    ) -> tuple[bool, list[Event] | None] | IsolateError:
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

    def _step_maybe_panic(
        self,
    ) -> tuple[bool, list[Event] | None] | IsolateError:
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
                    return IsolateError(message=f"unable to await: {result}")
                event = result

                events.append(event)

            return done(), events

        elif isinstance(instr, Exit):
            self._pc += 1
            return done(), None

        elif isinstance(instr, Jump):
            self._pc = instr.loc
            return done(), None

        elif isinstance(instr, Nop):
            self._pc += 1
            return done(), None

        return IsolateError(message="unknown Instruction")

    def _notify_maybe_panic(self, notify: EventNotify) -> IsolateError | None:
        if self._pc >= len(self._instructions):
            return IsolateError(message="isolate is done")

        instr = self._instructions[self._pc]
        if not isinstance(instr, Select):
            return IsolateError(message="not awaiting any events")

        err = instr.trigger[notify.index()](self._context, notify)
        if err is not None:
            return IsolateError(message=f"unable to resolve notify: {err}")

        self._pc += 1
        return None


def new_isolate(
    ctx: Context, instructions: list[Instruction], pc: int, tick: int
) -> Isolate:
    return Isolate(context=ctx, instructions=instructions, pc=pc, tick=tick)
