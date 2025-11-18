package py_test

import (
	"testing"
)

func TestTranspiler(t *testing.T) {
	tests := []transpileTestCase{
		{
			name: "basic async function with variable",
			input: `async def example(x: int) -> int:
    y: int = x + 1
    return y
`,
			want: `from deepslate import blocks as ds
def example(x: int) -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("y", ((ctx.get_var("x")) + (1)))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("y")))),
        ))
`,
		},
		{
			name: "if statement without else",
			input: `async def test(x: int) -> int:
    if x > 5:
        x = 10
    return x
`,
			want: `from deepslate import blocks as ds
def test(x: int) -> ProgramBlock:
    return ds.program(ds.body(
        ds.if_block(lambda ctx: (ctx.get_var("x")) > (5), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (10))),
            ), ds.body(ds.pass_block())),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
        ))
`,
		},
		{
			name: "if statement with else",
			input: `async def test(flag: bool) -> int:
    x: int = 0
    if flag:
        x = 20
    else:
        x = 30
    return x
`,
			want: `from deepslate import blocks as ds
def test(flag: bool) -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (0))),
        ds.if_block(lambda ctx: ctx.get_var("flag"), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (20))),
            ), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (30))),
            )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
        ))
`,
		},
		{
			name: "if statement with elif",
			input: `async def test(x: int) -> int:
    result: int = 0
    if x > 10:
        result = 1
    elif x > 5:
        result = 2
    else:
        result = 3
    return result
`,
			want: `from deepslate import blocks as ds
def test(x: int) -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("result", (0))),
        ds.if_block(lambda ctx: (ctx.get_var("x")) > (10), ds.body(
            ds.sync(lambda ctx: ctx.set_var("result", (1))),
            ), ds.body(
            ds.if_block(lambda ctx: (ctx.get_var("x")) > (5), ds.body(
                ds.sync(lambda ctx: ctx.set_var("result", (2))),
                ), ds.body(
                ds.sync(lambda ctx: ctx.set_var("result", (3))),
                )),
            )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("result")))),
        ))
`,
		},
		{
			name: "while loop",
			input: `async def test() -> int:
    x: int = 0
    while x < 3:
        x = x + 1
    return x
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (0))),
        ds.body_labeled("__label_17__",
            ds.if_block(lambda ctx: (ctx.get_var("x")) < (3), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", ((ctx.get_var("x")) + (1)))),
                ds.goto("__label_17__"),
                ), ds.body(ds.pass_block())),
            ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
        ))
`,
		},
		{
			name: "for loop without value",
			input: `async def test() -> int:
    items: list[int] = [1, 2, 3]
    sum: int = 0
    for i in items:
        sum = sum + i
    return sum
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("items", ([1, 2, 3]))),
        ds.sync(lambda ctx: ctx.set_var("sum", (0))),
        ds.body(
            ds.sync(lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled("__label_32__",
                ds.if_block(lambda ctx: (ctx.get_var("i") < len(ctx.get_var("items"))), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum")) + (ctx.get_var("i"))))),
                    ds.sync(lambda ctx: ctx.set_var("i", ((ctx.get_var("i") + 1)))),
                    ds.goto("__label_32__"),
                    ), ds.body(ds.pass_block())),
                ),
            ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("sum")))),
        ))
`,
		},
		{
			name: "for loop with enumerate",
			input: `async def test() -> int:
    items: list[int] = [10, 20, 30]
    sum: int = 0
    for i, v in enumerate(items):
        sum = sum + v
    return sum
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("items", ([10, 20, 30]))),
        ds.sync(lambda ctx: ctx.set_var("sum", (0))),
        ds.body(
            ds.sync(lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled("__label_32__",
                ds.if_block(lambda ctx: (ctx.get_var("i") < len(ctx.get_var("items"))), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("v", (ctx.get_var("items")[ctx.get_var("i")]))),
                    ds.sync(lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum")) + (ctx.get_var("v"))))),
                    ds.sync(lambda ctx: ctx.set_var("i", ((ctx.get_var("i") + 1)))),
                    ds.goto("__label_32__"),
                    ), ds.body(ds.pass_block())),
                ),
            ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("sum")))),
        ))
`,
		},
		{
			name: "match statement",
			input: `async def test(x: int) -> int:
    result: int = 0
    match x:
        case 1:
            result = 10
        case 2:
            result = 20
        case _:
            result = 30
    return result
`,
			want: `from deepslate import blocks as ds
def test(x: int) -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("result", (0))),
        ds.if_block(lambda ctx: (ctx.get_var("x")) == (1), ds.body(
            ds.sync(lambda ctx: ctx.set_var("result", (10))),
            ), ds.body(
            ds.if_block(lambda ctx: (ctx.get_var("x")) == (2), ds.body(
                ds.sync(lambda ctx: ctx.set_var("result", (20))),
                ), ds.body(
                ds.sync(lambda ctx: ctx.set_var("result", (30))),
                )),
            )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("result")))),
        ))
`,
		},
		{
			name: "list literal",
			input: `async def test() -> list[int]:
    numbers: list[int] = [1, 2, 3]
    return numbers
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("numbers", ([1, 2, 3]))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("numbers")))),
        ))
`,
		},
		{
			name: "boolean and string operations",
			input: `async def test() -> bool:
    flag: bool = True
    result: bool = flag and False
    return result
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("flag", (True))),
        ds.sync(lambda ctx: ctx.set_var("result", ((ctx.get_var("flag")) and (False)))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("result")))),
        ))
`,
		},
		{
			name: "unary not operator",
			input: `async def test() -> bool:
    flag: bool = True
    result: bool = not flag
    return result
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("flag", (True))),
        ds.sync(lambda ctx: ctx.set_var("result", ((not ctx.get_var("flag"))))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("result")))),
        ))
`,
		},
		{
			name: "json marshal tuple assignment",
			input: `async def test() -> bytes:
    data: list[int] = [1, 2, 3]
    bytes_data: bytes
    err: error
    bytes_data, err = json_marshal(data)
    return bytes_data
`,
			want: `from deepslate import blocks as ds
def test() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("data", ([1, 2, 3]))),
        ds.sync(lambda ctx: ctx.set_var("bytes_data", (b""))),
        ds.sync(lambda ctx: ctx.set_var("err", (None))),
        ds.json_marshal(lambda ctx: ctx.get_var("data"), lambda ctx, value0, value1: (ctx.set_var("__return_38_0__", (value0)), ctx.set_var("__return_38_1__", (value1)))),
        ds.sync(lambda ctx: ctx.set_var("bytes_data", (ctx.get_var("__return_38_0__")))),
        ds.sync(lambda ctx: ctx.set_var("err", (ds.err_cast(ctx.get_var("__return_38_1__"))))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("bytes_data")))),
        ))
`,
		},
	}

	runTestTable(t, tests, runTranspilerTest)
}

func TestTranspileErrors(t *testing.T) {
	tests := []transpileErrorTestCase{
		{
			name: "type mismatch on var decl",
			input: `async def test() -> int:
    x: int = "hello"
    return x
`,
			expectedError: "type int on lhs does not match type str on rhs",
		},
		{
			name: "if condition not bool",
			input: `async def test() -> int:
    if 42:
        x: int = 1
    return 0
`,
			expectedError: "type int on expression does not match expected type bool for conditions",
		},
		{
			name: "while condition not bool",
			input: `async def test() -> int:
    while 42:
        x: int = 1
    return 0
`,
			expectedError: "type int on expression does not match expected type bool for conditions",
		},
		{
			name: "symbol does not exist",
			input: `async def test() -> int:
    x: int = unknownVar
    return x
`,
			expectedError: "symbol does not exist",
		},
		{
			name: "binary expr type mismatch",
			input: `async def test() -> int:
    x: int = 42 + "hello"
    return x
`,
			expectedError: "type int on lhs does not match type str on rhs",
		},
		{
			name: "unary operator not with non-bool",
			input: `async def test() -> int:
    x: int = not 42
    return x
`,
			expectedError: "type int cannot be used with operator not",
		},
		{
			name: "unary operator - with non-numeric",
			input: `async def test() -> int:
    x: str = -"hello"
    return 0
`,
			expectedError: "type str cannot be used with operator -",
		},
		{
			name: "list literal element type mismatch",
			input: `async def test() -> list[int]:
    x: list[int] = [1, 2, "hello"]
    return x
`,
			expectedError: "type str on element does not match list type int",
		},
		{
			name: "json_unmarshal expects bytes",
			input: `async def test() -> int:
    data: str = "test"
    result: int
    err: error
    result, err = json_unmarshal(data, int)
    return result
`,
			expectedError: "json_unmarshal expects bytes but got str",
		},
		{
			name: "for loop requires list type",
			input: `async def test() -> int:
    x: int = 10
    for i in x:
        y: int = i
    return 0
`,
			expectedError: "for loop requires list type, got int",
		},
		{
			name: "match case type mismatch",
			input: `async def test(x: int) -> int:
    match x:
        case "hello":
            result: int = 1
    return 0
`,
			expectedError: "type str for case does not match type int on match expression",
		},
	}

	runTestTable(t, tests, runTranspilerErrorTest)
}
