package dython_test

import (
	"testing"
)

func TestTranspiler(t *testing.T) {
	tests := []transpileTestCase{
		{
			name:  "program skeleton",
			input: ``,
			want:  ``,
		},
		{
			name: "basic statements",
			input: `async def basic_statements() -> int:
    x: int = 42
    y: int = 10
    x = 5
    return y
`,
			want: `from deepslate import blocks as ds
def basic_statements() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (42))),
        ds.sync(lambda ctx: ctx.set_var("y", (10))),
        ds.sync(lambda ctx: ctx.set_var("x", (5))),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("y")))),
    ))
`,
		},
		{
			name: "expr statements",
			input: `async def arithmetic_expressions():
    x: int = 1
    y: int = 2
    a: int = 3
    b: int = 4
    n: int = 5
    flag: bool = False
    _ = x + y
    _ = a * b
    _ = n % 2
    _ = not flag
    _ = n
    _ = 42
    _ = "hello"
    _ = True
`,
			want: `from deepslate import blocks as ds
def arithmetic_expressions() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (1))),
        ds.sync(lambda ctx: ctx.set_var("y", (2))),
        ds.sync(lambda ctx: ctx.set_var("a", (3))),
        ds.sync(lambda ctx: ctx.set_var("b", (4))),
        ds.sync(lambda ctx: ctx.set_var("n", (5))),
        ds.sync(lambda ctx: ctx.set_var("flag", (False))),
        ds.sync(lambda ctx: ctx.set_var("_", ((ctx.get_var("x")) + (ctx.get_var("y"))))),
        ds.sync(lambda ctx: ctx.set_var("_", ((ctx.get_var("a")) * (ctx.get_var("b"))))),
        ds.sync(lambda ctx: ctx.set_var("_", ((ctx.get_var("n")) % (2)))),
        ds.sync(lambda ctx: ctx.set_var("_", ((not ctx.get_var("flag"))))),
        ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("n")))),
        ds.sync(lambda ctx: ctx.set_var("_", (42))),
        ds.sync(lambda ctx: ctx.set_var("_", ("hello"))),
        ds.sync(lambda ctx: ctx.set_var("_", (True))),
    ))
`,
		},
		{
			name: "slice literal",
			input: `async def slice_literals():
    x: int = 10
    y: int = 20
    _ = [1, 2, 3]
    _ = ["hello", "world"]
    _ = [True, False]
    _ = [x, y, 42]
`,
			want: `from deepslate import blocks as ds
def slice_literals() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("y", (20))),
        ds.sync(lambda ctx: ctx.set_var("_", ([1, 2, 3]))),
        ds.sync(lambda ctx: ctx.set_var("_", (["hello", "world"]))),
        ds.sync(lambda ctx: ctx.set_var("_", ([True, False]))),
        ds.sync(lambda ctx: ctx.set_var("_", ([ctx.get_var("x"), ctx.get_var("y"), 42]))),
    ))
`,
		},
		{
			name: "function calls",
			input: `async def effect_functions():
    data: bytes
    err: error
    data, err = http_listen("GET", "http://example.com")
    data, err = http_request("POST", "http://api.com", None, data)
    _ = data
    _ = err
    sleep(5.0)
`,
			want: `from deepslate import blocks as ds
def effect_functions() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("data", (b""))),
        ds.sync(lambda ctx: ctx.set_var("err", (None))),
        ds.http_listen(lambda ctx: "GET", lambda ctx: "http://example.com", lambda ctx, value0, value1: (ctx.set_var("__return_21_0__", (value0)), ctx.set_var("__return_21_1__", (value1)))),
        ds.sync(lambda ctx: ctx.set_var("data", (ctx.get_var("__return_21_0__")))),
        ds.sync(lambda ctx: ctx.set_var("err", (ds.err_cast(ctx.get_var("__return_21_1__"))))),
        ds.http_request(lambda ctx: "POST", lambda ctx: "http://api.com", lambda ctx: {}, lambda ctx: ctx.get_var("data"), lambda ctx, value0, value1: (ctx.set_var("__return_32_0__", (value0)), ctx.set_var("__return_32_1__", (value1)))),
        ds.sync(lambda ctx: ctx.set_var("data", (ctx.get_var("__return_32_0__")))),
        ds.sync(lambda ctx: ctx.set_var("err", (ds.err_cast(ctx.get_var("__return_32_1__"))))),
        ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("data")))),
        ds.sync(lambda ctx: ctx.set_var("_", (ds.err_cast(ctx.get_var("err"))))),
        ds.sleep(lambda ctx: 5.0),
    ))
`,
		},
		{
			name: "json marshal and unmarshal",
			input: `async def json_operations():
    data: list[int] = [1, 2, 3]
    bytes_data: bytes
    err: error
    bytes_data, err = json_marshal(data)
    _ = bytes_data
    numbers: list[int]
    numbers, err = json_unmarshal(bytes_data, list[int])
    _ = numbers
    _ = err
`,
			want: `from deepslate import blocks as ds
def json_operations() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("data", ([1, 2, 3]))),
        ds.sync(lambda ctx: ctx.set_var("bytes_data", (b""))),
        ds.sync(lambda ctx: ctx.set_var("err", (None))),
        ds.json_marshal(lambda ctx: ctx.get_var("data"), lambda ctx, value0, value1: (ctx.set_var("__return_36_0__", (value0)), ctx.set_var("__return_36_1__", (value1)))),
        ds.sync(lambda ctx: ctx.set_var("bytes_data", (ctx.get_var("__return_36_0__")))),
        ds.sync(lambda ctx: ctx.set_var("err", (ds.err_cast(ctx.get_var("__return_36_1__"))))),
        ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("bytes_data")))),
        ds.sync(lambda ctx: ctx.set_var("numbers", (None))),
        ds.json_unmarshal(lambda ctx: ctx.get_var("bytes_data"), lambda ctx, value0, value1: (ctx.set_var("__return_56_0__", (value0)), ctx.set_var("__return_56_1__", (value1)))),
        ds.sync(lambda ctx: ctx.set_var("numbers", (ctx.get_var("__return_56_0__")))),
        ds.sync(lambda ctx: ctx.set_var("err", (ds.err_cast(ctx.get_var("__return_56_1__"))))),
        ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("numbers")))),
        ds.sync(lambda ctx: ctx.set_var("_", (ds.err_cast(ctx.get_var("err"))))),
    ))
`,
		},
		{
			name: "if statement without else",
			input: `async def if_without_else():
    x: int = 10
    flag: bool = True
    if flag:
        x = 20
    return x
`,
			want: `from deepslate import blocks as ds
def if_without_else() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("flag", (True))),
        ds.if_(lambda ctx: ctx.get_var("flag"), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (20))),
        ), ds.body(ds.pass_block())),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "if statement with else",
			input: `async def if_with_else():
    x: int = 10
    flag: bool = True
    if flag:
        x = 20
    else:
        x = 30
    return x
`,
			want: `from deepslate import blocks as ds
def if_with_else() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("flag", (True))),
        ds.if_(lambda ctx: ctx.get_var("flag"), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (20))),
        ), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (30))),
        )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "if statement with else if",
			input: `async def if_else_if():
    x: int = 10
    a: bool = True
    b: bool = False
    if a:
        x = 20
    elif b:
        x = 30
    else:
        x = 40
    return x
`,
			want: `from deepslate import blocks as ds
def if_else_if() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("a", (True))),
        ds.sync(lambda ctx: ctx.set_var("b", (False))),
        ds.if_(lambda ctx: ctx.get_var("a"), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (20))),
        ), ds.body(
            ds.if_(lambda ctx: ctx.get_var("b"), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (30))),
            ), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (40))),
            )),
        )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "nested if statement",
			input: `async def nested_if():
    x: int = 10
    a: bool = True
    b: bool = False
    if a:
        if b:
            x = 20
        else:
            x = 30
    return x
`,
			want: `from deepslate import blocks as ds
def nested_if() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("a", (True))),
        ds.sync(lambda ctx: ctx.set_var("b", (False))),
        ds.if_(lambda ctx: ctx.get_var("a"), ds.body(
            ds.if_(lambda ctx: ctx.get_var("b"), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (20))),
            ), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (30))),
            )),
        ), ds.body(ds.pass_block())),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "switch statement",
			input: `async def switch_statement():
    x: int = 10
    match x:
        case 1:
            x = 20
        case 2:
            x = 30
        case _:
            x = 40
    return x
`,
			want: `from deepslate import blocks as ds
def switch_statement() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.if_(lambda ctx: (ctx.get_var("x")) == (1), ds.body(
            ds.sync(lambda ctx: ctx.set_var("x", (20))),
        ), ds.body(
            ds.if_(lambda ctx: (ctx.get_var("x")) == (2), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (30))),
            ), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (40))),
            )),
        )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "nested switch statement",
			input: `async def nested_switch():
    x: int = 10
    y: int = 20
    match x:
        case 1:
            match y:
                case 10:
                    x = 100
                case 20:
                    x = 200
        case 2:
            x = 30
    return x
`,
			want: `from deepslate import blocks as ds
def nested_switch() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (10))),
        ds.sync(lambda ctx: ctx.set_var("y", (20))),
        ds.if_(lambda ctx: (ctx.get_var("x")) == (1), ds.body(
            ds.if_(lambda ctx: (ctx.get_var("y")) == (10), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (100))),
            ), ds.body(
                ds.if_(lambda ctx: (ctx.get_var("y")) == (20), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("x", (200))),
                ), ds.body(ds.pass_block())),
            )),
        ), ds.body(
            ds.if_(lambda ctx: (ctx.get_var("x")) == (2), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", (30))),
            ), ds.body(ds.pass_block())),
        )),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "for loop with condition",
			input: `async def for_with_condition():
    x: int = 0
    while x < 3:
        x = x + 1
    return x
`,
			want: `from deepslate import blocks as ds
def for_with_condition() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("x", (0))),
        ds.body_labeled("__label_15__",
            ds.if_(lambda ctx: (ctx.get_var("x")) < (3), ds.body(
                ds.sync(lambda ctx: ctx.set_var("x", ((ctx.get_var("x")) + (1)))),
                ds.goto("__label_15__"),
            ), ds.body(ds.pass_block())),
        ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("x")))),
    ))
`,
		},
		{
			name: "for range with single variable",
			input: `async def range_single_var():
    nums: list[int] = [1, 2, 3]
    sum: int = 0
    for i in nums:
        sum = sum + i
    return sum
`,
			want: `from deepslate import blocks as ds
def range_single_var() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("nums", ([1, 2, 3]))),
        ds.sync(lambda ctx: ctx.set_var("sum", (0))),
        ds.body(
            ds.sync(lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled("__label_30__",
                ds.if_(lambda ctx: (ctx.get_var("i") < len(ctx.get_var("nums"))), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum")) + (ctx.get_var("i"))))),
                    ds.sync(lambda ctx: ctx.set_var("i", ((ctx.get_var("i") + 1)))),
                    ds.goto("__label_30__"),
                ), ds.body(ds.pass_block())),
            ),
        ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("sum")))),
    ))
`,
		},
		{
			name: "for range with two variables",
			input: `async def range_two_vars():
    nums: list[int] = [10, 20, 30]
    sum: int = 0
    for i, v in enumerate(nums):
        _ = i
        sum = sum + v
    return sum
`,
			want: `from deepslate import blocks as ds
def range_two_vars() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("nums", ([10, 20, 30]))),
        ds.sync(lambda ctx: ctx.set_var("sum", (0))),
        ds.body(
            ds.sync(lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled("__label_30__",
                ds.if_(lambda ctx: (ctx.get_var("i") < len(ctx.get_var("nums"))), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("v", (ctx.get_var("nums")[ctx.get_var("i")]))),
                    ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("i")))),
                    ds.sync(lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum")) + (ctx.get_var("v"))))),
                    ds.sync(lambda ctx: ctx.set_var("i", ((ctx.get_var("i") + 1)))),
                    ds.goto("__label_30__"),
                ), ds.body(ds.pass_block())),
            ),
        ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("sum")))),
    ))
`,
		},
		{
			name: "nested for range loops",
			input: `async def nested_range_loops():
    grid: list[list[int]] = [[1, 2], [3, 4]]
    sum: int = 0
    for i, row in enumerate(grid):
        for j, val in enumerate(row):
            _ = i
            _ = j
            sum = sum + val
    return sum
`,
			want: `from deepslate import blocks as ds
def nested_range_loops() -> ProgramBlock:
    return ds.program(ds.body(
        ds.sync(lambda ctx: ctx.set_var("grid", ([[1, 2], [3, 4]]))),
        ds.sync(lambda ctx: ctx.set_var("sum", (0))),
        ds.body(
            ds.sync(lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled("__label_39__",
                ds.if_(lambda ctx: (ctx.get_var("i") < len(ctx.get_var("grid"))), ds.body(
                    ds.sync(lambda ctx: ctx.set_var("row", (ctx.get_var("grid")[ctx.get_var("i")]))),
                    ds.body(
                        ds.sync(lambda ctx: ctx.set_var("j", (0))),
                        ds.body_labeled("__label_51__",
                            ds.if_(lambda ctx: (ctx.get_var("j") < len(ctx.get_var("row"))), ds.body(
                                ds.sync(lambda ctx: ctx.set_var("val", (ctx.get_var("row")[ctx.get_var("j")]))),
                                ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("i")))),
                                ds.sync(lambda ctx: ctx.set_var("_", (ctx.get_var("j")))),
                                ds.sync(lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum")) + (ctx.get_var("val"))))),
                                ds.sync(lambda ctx: ctx.set_var("j", ((ctx.get_var("j") + 1)))),
                                ds.goto("__label_51__"),
                            ), ds.body(ds.pass_block())),
                        ),
                    ),
                    ds.sync(lambda ctx: ctx.set_var("i", ((ctx.get_var("i") + 1)))),
                    ds.goto("__label_39__"),
                ), ds.body(ds.pass_block())),
            ),
        ),
        ds.ret(lambda ctx: ctx.set_var("__return__", (ctx.get_var("sum")))),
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
