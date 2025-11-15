from deepslate.errors import IsolateError, BlockError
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
        self.context = context
        self.pc = pc
        self.tick = tick
        self.instructions = instructions

    def get_pc(self) -> int:
        return self.pc

    def get_tick(self) -> int:
        return self.tick

    def get_context(self) -> Context:
        return self.context

    def run(
        self, notify: EventNotify | None
    ) -> list[Event] | None | IsolateError:
        if notify is not None:
            notify_err = self._notify(notify)
            if notify_err is not None:
                return notify_err

        done = False
        pending: list[Event] | None = None
        err: IsolateError | None = None

        while True:
            result = self._step()
            if isinstance(result, IsolateError):
                return result
            done, pending = result

            if done or (pending is not None and len(pending) > 0):
                return pending

    def run_step(
        self, notify: EventNotify | None
    ) -> tuple[bool, list[Event] | None] | IsolateError:
        if notify is not None:
            err = self._notify(notify)
            if err is not None:
                return err

        return self._step()

    def _step(
        self,
    ) -> tuple[bool, list[Event] | None] | IsolateError:
        try:
            result = self._step_maybe_panic()
            self.tick += 1
            return result
        except Exception as r:
            self.tick += 1
            return IsolateError(message=f"isolate panicked on step: {r}", error=r)

    def _notify(self, notify: EventNotify) -> IsolateError | None:
        try:
            return self._notify_maybe_panic(notify)
        except Exception as r:
            return IsolateError(message=f"isolate panicked on notify: {r}", error=r)

    def _step_maybe_panic(
        self,
    ) -> tuple[bool, list[Event] | None] | IsolateError:
        if self.pc >= len(self.instructions):
            return True, None

        def done() -> bool:
            return self.pc >= len(self.instructions)

        instr = self.instructions[self.pc]

        if isinstance(instr, Step):
            instr.stmt(self.context)
            self.pc += 1
            return done(), None

        elif isinstance(instr, Branch):
            cond = instr.pred(self.context)
            if cond:
                self.pc += 1
                return done(), None

            self.pc = instr.no
            return done(), None

        elif isinstance(instr, Select):
            events: list[Event] = []

            for start in instr.start:
                result = start(self.context)
                if isinstance(result, BlockError):
                    return IsolateError(message=f"unable to await: {result}")
                event = result

                events.append(event)

            return done(), events

        elif isinstance(instr, Exit):
            self.pc += 1
            return done(), None

        elif isinstance(instr, Jump):
            self.pc = instr.loc
            return done(), None

        elif isinstance(instr, Nop):
            self.pc += 1
            return done(), None

        return IsolateError(message="unknown Instruction")

    def _notify_maybe_panic(self, notify: EventNotify) -> IsolateError | None:
        if self.pc >= len(self.instructions):
            return IsolateError(message="isolate is done")

        instr = self.instructions[self.pc]
        if not isinstance(instr, Select):
            return IsolateError(message="not awaiting any events")

        err = instr.trigger[notify.index()](self.context, notify)
        if err is not None:
            return IsolateError(message=f"unable to resolve notify: {err}")

        self.pc += 1
        return None


def new_isolate(
    ctx: Context, instructions: list[Instruction], pc: int, tick: int
) -> Isolate:
    return Isolate(context=ctx, instructions=instructions, pc=pc, tick=tick)
