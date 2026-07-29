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
def basic_statements() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (42))),
        ds.sync(3, lambda ctx: ctx.set_var("y", (10))),
        ds.sync(4, lambda ctx: ctx.set_var("x", (5))),
        ds.ret(5, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("y", int))))), <input>, "basic_statements")
`,
		},
		{
			name: "expr statements",
			input: `async def arithmetic_expressions() -> None:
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
def arithmetic_expressions() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (1))),
        ds.sync(3, lambda ctx: ctx.set_var("y", (2))),
        ds.sync(4, lambda ctx: ctx.set_var("a", (3))),
        ds.sync(5, lambda ctx: ctx.set_var("b", (4))),
        ds.sync(6, lambda ctx: ctx.set_var("n", (5))),
        ds.sync(7, lambda ctx: ctx.set_var("flag", (False))),
        ds.sync(8, lambda ctx: ctx.set_var("_", ((ctx.get_var("x", int)) + (ctx.get_var("y", int))))),
        ds.sync(9, lambda ctx: ctx.set_var("_", ((ctx.get_var("a", int)) * (ctx.get_var("b", int))))),
        ds.sync(10, lambda ctx: ctx.set_var("_", ((ctx.get_var("n", int)) % (2)))),
        ds.sync(11, lambda ctx: ctx.set_var("_", ((not ctx.get_var("flag", bool))))),
        ds.sync(12, lambda ctx: ctx.set_var("_", (ctx.get_var("n", int)))),
        ds.sync(13, lambda ctx: ctx.set_var("_", (42))),
        ds.sync(14, lambda ctx: ctx.set_var("_", ("hello"))),
        ds.sync(15, lambda ctx: ctx.set_var("_", (True)))), <input>, "arithmetic_expressions")
`,
		},
		{
			name: "slice literal",
			input: `async def slice_literals() -> None:
    x: int = 10
    y: int = 20
    _ = [1, 2, 3]
    _ = ["hello", "world"]
    _ = [True, False]
    _ = [x, y, 42]
`,
			want: `from deepslate import blocks as ds
def slice_literals() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("y", (20))),
        ds.sync(4, lambda ctx: ctx.set_var("_", ([1, 2, 3]))),
        ds.sync(5, lambda ctx: ctx.set_var("_", (["hello", "world"]))),
        ds.sync(6, lambda ctx: ctx.set_var("_", ([True, False]))),
        ds.sync(7, lambda ctx: ctx.set_var("_", ([ctx.get_var("x", int), ctx.get_var("y", int), 42])))), <input>, "slice_literals")
`,
		},
		{
			name: "function calls",
			input: `async def effect_functions() -> None:
    data: bytes | DSError
    data = await http_listen("GET", "http://example.com")
    _ = data
    await sleep(5.0)
`,
			want: `from deepslate import blocks as ds
def effect_functions() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("data", (b""))),
        http_listen.impl(3, lambda ctx: "GET", lambda ctx: "http://example.com", lambda ctx, value: (ctx.set_var("__temp_20_0__", (value)))),
        ds.sync(3, lambda ctx: ctx.set_var("data", (ctx.get_var("__temp_20_0__", bytes)))),
        ds.sync(4, lambda ctx: ctx.set_var("_", (ctx.get_var("data", bytes)))),
        sleep.impl(5, lambda ctx: 5.0)), <input>, "effect_functions")
`,
		},
		{
			name: "http listen excl write response",
			input: `async def echo_excl() -> None:
    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)
    data = body(handle)
    w(201, data)
`,
			want: `from deepslate import blocks as ds
def echo_excl() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("handle", (None))),
        http_listen_excl.impl(3, lambda ctx: "POST", lambda ctx: "/echo", lambda ctx, value: (ctx.set_volatile_var("__temp_18_0__", (value)))),
        ds.sync(3, lambda ctx: ctx.set_volatile_var("handle", (ctx.get_volatile_var("__temp_18_0__")))),
        ds.sync(4, lambda ctx: ctx.set_volatile_var("w", (writer(ctx.get_volatile_var("handle"))))),
        ds.sync(5, lambda ctx: ctx.set_var("data", (body(ctx.get_volatile_var("handle"))))),
        ds.sync(6, lambda ctx: ctx.get_volatile_var("w")(201, ctx.get_var("data", bytes)))), <input>, "echo_excl")
`,
		},
		{
			name: "http listen with timeout",
			input: `async def timeout_listen() -> None:
    data: bytes | DSError
    data = await http_listen_with_timeout("POST", "/listen", 5.0)
    _ = data
`,
			want: `from deepslate import blocks as ds
def timeout_listen() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("data", (b""))),
        http_listen_with_timeout.impl(3, lambda ctx: "POST", lambda ctx: "/listen", lambda ctx: 5.0, lambda ctx, value: (ctx.set_var("__temp_20_0__", (value)))),
        ds.sync(3, lambda ctx: ctx.set_var("data", (ctx.get_var("__temp_20_0__", bytes)))),
        ds.sync(4, lambda ctx: ctx.set_var("_", (ctx.get_var("data", bytes))))), <input>, "timeout_listen")
`,
		},
		{
			name: "http listen excl with timeout",
			input: `async def timeout_excl() -> None:
    handle: HttpListenExclHandle | DSError
    handle = await http_listen_excl_with_timeout("POST", "/excl", 5.0)
    _ = handle
`,
			want: `from deepslate import blocks as ds
def timeout_excl() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("handle", (None))),
        http_listen_excl_with_timeout.impl(3, lambda ctx: "POST", lambda ctx: "/excl", lambda ctx: 5.0, lambda ctx, value: (ctx.set_volatile_var("__temp_20_0__", (value)))),
        ds.sync(3, lambda ctx: ctx.set_volatile_var("handle", (ctx.get_volatile_var("__temp_20_0__")))),
        ds.sync(4, lambda ctx: ctx.set_volatile_var("_", (ctx.get_volatile_var("handle"))))), <input>, "timeout_excl")
`,
		},
		{
			name: "json marshal and unmarshal",
			input: `async def json_operations() -> None:
    data: list[int] = [1, 2, 3]
    bytes_data: bytes | DSError
    bytes_data = await json_marshal(data)
    _ = bytes_data
    numbers: list[int] | DSError
    if isinstance(bytes_data, bytes):
        numbers = await json_unmarshal[list[int]](bytes_data)
    _ = numbers
`,
			want: `from deepslate import blocks as ds
def json_operations() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("data", ([1, 2, 3]))),
        ds.sync(3, lambda ctx: ctx.set_var("bytes_data", (b""))),
        json_marshal.impl(4, lambda ctx: ctx.get_var("data", list[int]), lambda ctx, value: (ctx.set_var("__temp_35_0__", (value)))),
        ds.sync(4, lambda ctx: ctx.set_var("bytes_data", (ctx.get_var("__temp_35_0__", bytes)))),
        ds.sync(5, lambda ctx: ctx.set_var("_", (ctx.get_var("bytes_data", bytes)))),
        ds.sync(6, lambda ctx: ctx.set_var("numbers", ([]))),
        ds.if_(7, lambda ctx: isinstance(ctx.get_var("bytes_data", bytes), bytes), ds.body(60,
            json_unmarshal.impl(8, lambda ctx: ctx.get_var("bytes_data", bytes), list[int], lambda ctx, value: (ctx.set_var("__temp_66_0__", (value)))),
            ds.sync(8, lambda ctx: ctx.set_var("numbers", (ctx.get_var("__temp_66_0__", list[int]))))), ds.body(7, ds.pass_(7))),
        ds.sync(9, lambda ctx: ctx.set_var("_", (ctx.get_var("numbers", list[int]))))), <input>, "json_operations")
`,
		},
		{
			name: "isinstance expression",
			input: `async def isinstance_check() -> None:
    value: int = 42
    result: bool
    result = isinstance(value, int)
    _ = result
`,
			want: `from deepslate import blocks as ds
def isinstance_check() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("value", (42))),
        ds.sync(3, lambda ctx: ctx.set_var("result", (False))),
        ds.sync(4, lambda ctx: ctx.set_var("result", (isinstance(ctx.get_var("value", int), int)))),
        ds.sync(5, lambda ctx: ctx.set_var("_", (ctx.get_var("result", bool))))), <input>, "isinstance_check")
`,
		},
		{
			name: "if statement without else",
			input: `async def if_without_else() -> int:
    x: int = 10
    flag: bool = True
    if flag:
        x = 20
    return x
`,
			want: `from deepslate import blocks as ds
def if_without_else() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("flag", (True))),
        ds.if_(4, lambda ctx: ctx.get_var("flag", bool), ds.body(25,
            ds.sync(5, lambda ctx: ctx.set_var("x", (20)))), ds.body(4, ds.pass_(4))),
        ds.ret(6, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "if_without_else")
`,
		},
		{
			name: "if statement with else",
			input: `async def if_with_else() -> int:
    x: int = 10
    flag: bool = True
    if flag:
        x = 20
    else:
        x = 30
    return x
`,
			want: `from deepslate import blocks as ds
def if_with_else() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("flag", (True))),
        ds.if_(4, lambda ctx: ctx.get_var("flag", bool), ds.body(25,
            ds.sync(5, lambda ctx: ctx.set_var("x", (20)))), ds.body(34,
            ds.sync(7, lambda ctx: ctx.set_var("x", (30))))),
        ds.ret(8, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "if_with_else")
`,
		},
		{
			name: "if statement with else if",
			input: `async def if_else_if() -> int:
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
def if_else_if() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("a", (True))),
        ds.sync(4, lambda ctx: ctx.set_var("b", (False))),
        ds.if_(5, lambda ctx: ctx.get_var("a", bool), ds.body(31,
            ds.sync(6, lambda ctx: ctx.set_var("x", (20)))), ds.body(40,
            ds.if_(7, lambda ctx: ctx.get_var("b", bool), ds.body(41,
                ds.sync(8, lambda ctx: ctx.set_var("x", (30)))), ds.body(50,
                ds.sync(10, lambda ctx: ctx.set_var("x", (40))))))),
        ds.ret(11, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "if_else_if")
`,
		},
		{
			name: "nested if statement",
			input: `async def nested_if() -> int:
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
def nested_if() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("a", (True))),
        ds.sync(4, lambda ctx: ctx.set_var("b", (False))),
        ds.if_(5, lambda ctx: ctx.get_var("a", bool), ds.body(31,
            ds.if_(6, lambda ctx: ctx.get_var("b", bool), ds.body(36,
                ds.sync(7, lambda ctx: ctx.set_var("x", (20)))), ds.body(45,
                ds.sync(9, lambda ctx: ctx.set_var("x", (30)))))), ds.body(5, ds.pass_(5))),
        ds.ret(10, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "nested_if")
`,
		},
		{
			name: "switch statement",
			input: `async def switch_statement() -> int:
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
def switch_statement() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.if_(4, lambda ctx: (ctx.get_var("x", int)) == (1), ds.body(22,
            ds.sync(5, lambda ctx: ctx.set_var("x", (20)))), ds.body(6,
            ds.if_(6, lambda ctx: (ctx.get_var("x", int)) == (2), ds.body(32,
                ds.sync(7, lambda ctx: ctx.set_var("x", (30)))), ds.body(42,
                ds.sync(9, lambda ctx: ctx.set_var("x", (40))))))),
        ds.ret(10, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "switch_statement")
`,
		},
		{
			name: "nested switch statement",
			input: `async def nested_switch() -> int:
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
def nested_switch() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("y", (20))),
        ds.if_(5, lambda ctx: (ctx.get_var("x", int)) == (1), ds.body(28,
            ds.if_(7, lambda ctx: (ctx.get_var("y", int)) == (10), ds.body(38,
                ds.sync(8, lambda ctx: ctx.set_var("x", (100)))), ds.body(9,
                ds.if_(9, lambda ctx: (ctx.get_var("y", int)) == (20), ds.body(48,
                    ds.sync(10, lambda ctx: ctx.set_var("x", (200)))), ds.body(6, ds.pass_(6)))))), ds.body(11,
            ds.if_(11, lambda ctx: (ctx.get_var("x", int)) == (2), ds.body(60,
                ds.sync(12, lambda ctx: ctx.set_var("x", (30)))), ds.body(4, ds.pass_(4))))),
        ds.ret(13, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "nested_switch")
`,
		},
		{
			name: "for loop with condition",
			input: `async def for_with_condition() -> int:
    x: int = 0
    while x < 3:
        x = x + 1
    return x
`,
			want: `from deepslate import blocks as ds
def for_with_condition() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (0))),
        ds.body_labeled(3, "__label_17__",
            ds.if_(3, lambda ctx: (ctx.get_var("x", int)) < (3), ds.body(3,
                ds.sync(4, lambda ctx: ctx.set_var("x", ((ctx.get_var("x", int)) + (1)))),
                ds.goto(3, "__label_17__")), ds.body(3, ds.pass_(3)))),
        ds.ret(5, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "for_with_condition")
`,
		},
		{
			name: "for range with single variable",
			input: `async def range_single_var() -> int:
    nums: list[int] = [1, 2, 3]
    sum: int = 0
    for i in nums:
        sum = sum + i
    return sum
`,
			want: `from deepslate import blocks as ds
def range_single_var() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("nums", ([1, 2, 3]))),
        ds.sync(3, lambda ctx: ctx.set_var("sum", (0))),
        ds.body(4,
            ds.sync(4, lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled(4, "__label_32__",
                ds.if_(4, lambda ctx: (ctx.get_var("i", int) < len(ctx.get_var("nums", list[int]))), ds.body(4,
                    ds.sync(5, lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum", int)) + (ctx.get_var("i", int))))),
                    ds.sync(4, lambda ctx: ctx.set_var("i", ((ctx.get_var("i", int) + 1)))),
                    ds.goto(4, "__label_32__")), ds.body(4, ds.pass_(4))))),
        ds.ret(6, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("sum", int))))), <input>, "range_single_var")
`,
		},
		{
			name: "for range with two variables",
			input: `async def range_two_vars() -> int:
    nums: list[int] = [10, 20, 30]
    sum: int = 0
    for i, v in enumerate(nums):
        _ = i
        sum = sum + v
    return sum
`,
			want: `from deepslate import blocks as ds
def range_two_vars() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("nums", ([10, 20, 30]))),
        ds.sync(3, lambda ctx: ctx.set_var("sum", (0))),
        ds.body(4,
            ds.sync(4, lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled(4, "__label_32__",
                ds.if_(4, lambda ctx: (ctx.get_var("i", int) < len(ctx.get_var("nums", list[int]))), ds.body(4,
                    ds.sync(4, lambda ctx: ctx.set_var("v", (ctx.get_var("nums", list[int])[ctx.get_var("i", int)]))),
                    ds.sync(5, lambda ctx: ctx.set_var("_", (ctx.get_var("i", int)))),
                    ds.sync(6, lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum", int)) + (ctx.get_var("v", int))))),
                    ds.sync(4, lambda ctx: ctx.set_var("i", ((ctx.get_var("i", int) + 1)))),
                    ds.goto(4, "__label_32__")), ds.body(4, ds.pass_(4))))),
        ds.ret(7, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("sum", int))))), <input>, "range_two_vars")
`,
		},
		{
			name: "nested for range loops",
			input: `async def nested_range_loops() -> int:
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
def nested_range_loops() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("grid", ([[1, 2], [3, 4]]))),
        ds.sync(3, lambda ctx: ctx.set_var("sum", (0))),
        ds.body(4,
            ds.sync(4, lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled(4, "__label_41__",
                ds.if_(4, lambda ctx: (ctx.get_var("i", int) < len(ctx.get_var("grid", list[list[int]]))), ds.body(4,
                    ds.sync(4, lambda ctx: ctx.set_var("row", (ctx.get_var("grid", list[list[int]])[ctx.get_var("i", int)]))),
                    ds.body(5,
                        ds.sync(5, lambda ctx: ctx.set_var("j", (0))),
                        ds.body_labeled(5, "__label_53__",
                            ds.if_(5, lambda ctx: (ctx.get_var("j", int) < len(ctx.get_var("row", list[int]))), ds.body(5,
                                ds.sync(5, lambda ctx: ctx.set_var("val", (ctx.get_var("row", list[int])[ctx.get_var("j", int)]))),
                                ds.sync(6, lambda ctx: ctx.set_var("_", (ctx.get_var("i", int)))),
                                ds.sync(7, lambda ctx: ctx.set_var("_", (ctx.get_var("j", int)))),
                                ds.sync(8, lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum", int)) + (ctx.get_var("val", int))))),
                                ds.sync(5, lambda ctx: ctx.set_var("j", ((ctx.get_var("j", int) + 1)))),
                                ds.goto(5, "__label_53__")), ds.body(5, ds.pass_(5))))),
                    ds.sync(4, lambda ctx: ctx.set_var("i", ((ctx.get_var("i", int) + 1)))),
                    ds.goto(4, "__label_41__")), ds.body(4, ds.pass_(4))))),
        ds.ret(9, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("sum", int))))), <input>, "nested_range_loops")
`,
		},
		{
			name: "dict literal",
			input: `async def dict_literals() -> None:
    _ = {"a": 1, "b": 2}
    _ = {}
`,
			want: `from deepslate import blocks as ds
def dict_literals() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("_", ({"a": 1, "b": 2}))),
        ds.sync(3, lambda ctx: ctx.set_var("_", ({})))), <input>, "dict_literals")
`,
		},
		{
			name: "dict var decl zero value",
			input: `async def dict_var_decl() -> None:
    x: dict[str, int]
    _ = x
`,
			want: `from deepslate import blocks as ds
def dict_var_decl() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", ({}))),
        ds.sync(3, lambda ctx: ctx.set_var("_", (ctx.get_var("x", dict[str, int]))))), <input>, "dict_var_decl")
`,
		},
		{
			name: "for range over dict",
			input: `async def for_over_dict() -> int:
    d: dict[int, int] = {1: 10, 2: 20}
    sum: int = 0
    for i in d:
        sum = sum + i
    return sum
`,
			want: `from deepslate import blocks as ds
def for_over_dict() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("d", ({1: 10, 2: 20}))),
        ds.sync(3, lambda ctx: ctx.set_var("sum", (0))),
        ds.body(4,
            ds.sync(4, lambda ctx: ctx.set_var("i", (0))),
            ds.body_labeled(4, "__label_36__",
                ds.if_(4, lambda ctx: (ctx.get_var("i", int) < len(ctx.get_var("d", dict[int, int]))), ds.body(4,
                    ds.sync(5, lambda ctx: ctx.set_var("sum", ((ctx.get_var("sum", int)) + (ctx.get_var("i", int))))),
                    ds.sync(4, lambda ctx: ctx.set_var("i", ((ctx.get_var("i", int) + 1)))),
                    ds.goto(4, "__label_36__")), ds.body(4, ds.pass_(4))))),
        ds.ret(6, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("sum", int))))), <input>, "for_over_dict")
`,
		},
		{
			name: "flow with params",
			input: `async def greet(name: str, count: int) -> None:
    _ = name
    _ = count
`,
			want: `from deepslate import blocks as ds
def greet() -> ds.ProgramBlock:
    return ds.program(ds.body(15,
        ds.sync(1, lambda ctx: ctx.set_var("name", (ctx.get_var("name", str)))),
        ds.sync(1, lambda ctx: ctx.set_var("count", (ctx.get_var("count", int)))),
        ds.sync(2, lambda ctx: ctx.set_var("_", (ctx.get_var("name", str)))),
        ds.sync(3, lambda ctx: ctx.set_var("_", (ctx.get_var("count", int))))), <input>, "greet")
`,
		},
		{
			name: "return without expression",
			input: `async def void_return() -> None:
    x: int = 10
    _ = x
    return
`,
			want: `from deepslate import blocks as ds
def void_return() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (10))),
        ds.sync(3, lambda ctx: ctx.set_var("_", (ctx.get_var("x", int)))),
        ds.ret(4, lambda ctx: None)), <input>, "void_return")
`,
		},
		{
			name: "task group",
			input: `async def task_group_test() -> None:
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(2)
    dpslio.create_task(child_a())
    dpslio.create_task(child_b())
    await wg.wait()
    x: int = 1
`,
			want: `from deepslate import blocks as ds
def task_group_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.wait_group(2, lambda ctx: 0, lambda ctx, id: ctx.set_var("wg", id)),
        ds.wait_group_add(3, lambda ctx: ctx.get_var("wg", ds.WgRef), lambda ctx: 2),
        ds.sub_program(4, "child_a", lambda ctx: {},
        lambda ctx, id: ctx.set_var("__temp_4_0__", id)),
        ds.sub_program(5, "child_b", lambda ctx: {},
        lambda ctx, id: ctx.set_var("__temp_5_0__", id)),
        ds.wait(6, lambda ctx: ctx.get_var("wg", ds.WgRef)),
        ds.sync(7, lambda ctx: ctx.set_var("x", (1)))), <input>, "task_group_test")
`,
		},
		{
			name: "queue and lock primitives",
			input: `async def sync_primitives() -> None:
    q: dpslio.Queue[int] = dpslio.Queue[int]()
    await q.put(42)
    x: int
    x = await q.get()
    _ = x
    mu: dpslio.Lock = dpslio.Lock()
    await mu.acquire()
    await mu.release()
`,
			want: `from deepslate import blocks as ds
def sync_primitives() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.chan(2, lambda ctx, id: ctx.set_var("q", id)),
        ds.send(3, lambda ctx: ctx.get_var("q", ds.ChanRef[int]), lambda ctx: 42),
        ds.sync(4, lambda ctx: ctx.set_var("x", (0))),
        ds.recv(5, lambda ctx: ctx.get_var("q", ds.ChanRef[int]), lambda ctx, v: ctx.set_var("__temp_43_0__", v), int),
        ds.sync(5, lambda ctx: ctx.set_var("x", (ctx.get_var("__temp_43_0__", int)))),
        ds.sync(6, lambda ctx: ctx.set_var("_", (ctx.get_var("x", int)))),
        ds.mutex(7, lambda ctx, id: ctx.set_var("mu", id)),
        ds.acquire(8, lambda ctx: ctx.get_var("mu", ds.MutexRef)),
        ds.release(9, lambda ctx: ctx.get_var("mu", ds.MutexRef))), <input>, "sync_primitives")
`,
		},
		{
			name: "pure function call",
			input: `async def pure_call_test() -> int:
    x: int = pure_add(1, 2)
    return x
`,
			want: `from deepslate import blocks as ds
def pure_call_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.sync(2, lambda ctx: ctx.set_var("x", (pure_add(1, 2)))),
        ds.ret(3, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", int))))), <input>, "pure_call_test")
`,
		},
		{
			name: "impure function call",
			input: `async def impure_call_test() -> str:
    await impure_log("hello")
    x: str = await impure_read("file.txt")
    return x
`,
			want: `from deepslate import blocks as ds
def impure_call_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.impure(2, lambda ctx: impure_log.impl("hello")),
        ds.impure(3, lambda ctx: ctx.set_var("__temp_22_0__", (impure_read.impl("file.txt")))),
        ds.sync(3, lambda ctx: ctx.set_var("x", (ctx.get_var("__temp_22_0__", str)))),
        ds.ret(4, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("x", str))))), <input>, "impure_call_test")
`,
		},
		{
			name: "program function call as expression",
			input: `async def program_call_test() -> int:
    result: int = await child_ret()
    return result
`,
			want: `from deepslate import blocks as ds
def program_call_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.call(2, "child_ret", "child_ret", lambda ctx: {},
        [lambda ctx, callee_ctx: ctx.set_var("__temp_16_1__", ds.get_return(callee_ctx, 0, int))]),
        ds.sync(2, lambda ctx: ctx.set_var("result", (ctx.get_var("__temp_16_1__", int)))),
        ds.ret(3, lambda ctx: ctx.set_var("__return_0__", (ctx.get_var("result", int))))), <input>, "program_call_test")
`,
		},
		{
			name: "done task group",
			input: `async def done_test() -> None:
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add(1)
    await wg.done()
`,
			want: `from deepslate import blocks as ds
def done_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.wait_group(2, lambda ctx: 0, lambda ctx, id: ctx.set_var("wg", id)),
        ds.wait_group_add(3, lambda ctx: ctx.get_var("wg", ds.WgRef), lambda ctx: 1),
        ds.done(4, lambda ctx: ctx.get_var("wg", ds.WgRef))), <input>, "done_test")
`,
		},
		{
			name: "select statement",
			input: `async def select_test() -> None:
    q1: dpslio.Queue[int] = dpslio.Queue[int]()
    q2: dpslio.Queue[str] = dpslio.Queue[str]()
    x: int = 0
    match dpslio.select:
        case _ if val := await q1.get():
            x = val
        case _ if await q2.get():
            x = 1
        case _:
            x = 2
`,
			want: `from deepslate import blocks as ds
def select_test() -> ds.ProgramBlock:
    return ds.program(ds.body(8,
        ds.chan(2, lambda ctx, id: ctx.set_var("q1", id)),
        ds.chan(3, lambda ctx, id: ctx.set_var("q2", id)),
        ds.sync(4, lambda ctx: ctx.set_var("x", (0))),
        ds.recv_any(5, 2, True, lambda ctx: [ctx.get_var("q1", ds.ChanRef[int]), ctx.get_var("q2", ds.ChanRef[str])], lambda ctx, data, idx: (ctx.set_var("__select_53_data__", (data)), ctx.set_var("__select_53_idx__", (idx)))),
        ds.if_(6, lambda ctx: (ctx.get_var("__select_53_idx__", int) == 0), ds.body(6,
            ds.deser(6, lambda ctx: ctx.get_var("__select_53_data__", bytes), int, lambda ctx, v: ctx.set_var("val", (v))),
            ds.sync(7, lambda ctx: ctx.set_var("x", (ctx.get_var("val", int))))), ds.body(8,
            ds.if_(8, lambda ctx: (ctx.get_var("__select_53_idx__", int) == 1), ds.body(8,
                ds.sync(9, lambda ctx: ctx.set_var("x", (1)))), ds.body(96,
                ds.sync(11, lambda ctx: ctx.set_var("x", (2)))))))), <input>, "select_test")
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
			expectedError: "symbol unknownVar does not exist",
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
    result = await json_unmarshal[int](data)
    return result
`,
			expectedError: "json_unmarshal argument 1 expects type bytes but got str",
		},
		{
			name: "for loop requires list type",
			input: `async def test() -> int:
    x: int = 10
    for i in x:
        y: int = i
    return 0
`,
			expectedError: "type int cannot be used for range",
		},
		{
			name: "match case type mismatch",
			input: `async def test(x: int) -> int:
    match x:
        case "hello":
            result: int = 1
    return 0
`,
			expectedError: "type str for case does not match type int on switch tag",
		},
		{
			name: "return without value in function with return type",
			input: `async def test() -> int:
    return
`,
			expectedError: "return without value in function with return type int",
		},
		{
			name: "dict literal key type mismatch",
			input: `async def test() -> None:
    x: dict[str, int] = {"a": 1, 2: 3}
    _ = x
`,
			expectedError: "type int on key does not match dict key type str",
		},
		{
			name: "dict literal value type mismatch",
			input: `async def test() -> None:
    x: dict[str, int] = {"a": 1, "b": "hello"}
    _ = x
`,
			expectedError: "type str on value does not match dict value type int",
		},
		{
			name: "rhs has no value",
			input: `async def test() -> None:
    x: int = 0
    x = await sleep(1.0)
`,
			expectedError: "rhs has no value",
		},
		{
			name: "return type mismatch",
			input: `async def test() -> int:
    return "hello"
`,
			expectedError: "type str on return expression does not match type int for return",
		},
		{
			name: "operator and requires bool operands",
			input: `async def test() -> bool:
    return 1 and 2
`,
			expectedError: "operator and requires bool operands",
		},
		{
			name: "operator + requires numeric operands",
			input: `async def test() -> str:
    x: str = "a" + "b"
    return x
`,
			expectedError: "operator + requires numeric operands",
		},
		{
			name: "function not defined",
			input: `async def test() -> None:
    x: int = not_a_func(1)
    _ = x
`,
			expectedError: "not_a_func is not defined",
		},
		{
			name: "function metadata error",
			input: `async def test() -> None:
    x: int = broken_func(1)
    _ = x
`,
			expectedError: "broken_func is deprecated",
		},
		{
			name: "multiple return values not supported",
			input: `async def test() -> None:
    x: int = multi_ret(1)
    _ = x
`,
			expectedError: "multiple return values not supported",
		},
		{
			name: "type parameter not supported",
			input: `async def test() -> None:
    x: int = no_type_param[int](1)
    _ = x
`,
			expectedError: "type parameter not supported for no_type_param",
		},
		{
			name: "requires a type parameter",
			input: `async def test() -> None:
    x: int = needs_type_param(b"hello")
    _ = x
`,
			expectedError: "needs_type_param requires a type parameter",
		},
		{
			name: "wrong number of arguments",
			input: `async def test() -> None:
    x: int = pure_add(1, 2, 3)
    _ = x
`,
			expectedError: "pure_add requires 2 argument(s)",
		},
		{
			name: "block call requires await",
			input: `async def test() -> None:
    sleep(1.0)
`,
			expectedError: "sleep requires await",
		},
		{
			name: "write resp func ref held across await",
			input: `async def test() -> None:
    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)
    await sleep(1.0)
    w(200, b"late")
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "http listen handle held across await",
			input: `async def test() -> None:
    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    await sleep(1.0)
    data = body(handle)
    _ = data
`,
			expectedError: "cannot hold handle across await point",
		},
		{
			name: "write resp func ref held across create_task",
			input: `async def test() -> None:
    handle: HttpListenExclHandle | DSError
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)

    dpslio.create_task(child_a())

    w(200, b"late")
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "write resp func ref held across select",
			input: `async def test() -> None:
    ch: dpslio.Queue[int] = dpslio.Queue[int]()

    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)

    match dpslio.select:
        case _ if v := await ch.get():
            _ = v
            w(200, b"late")
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "write resp func ref held across await in loop",
			input: `async def test() -> None:
    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)

    while True:
        w(200, b"loop")
        await sleep(1.0)
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "write resp func ref await not supported",
			input: `async def test() -> None:
    handle: HttpListenExclHandle
    handle = await http_listen_excl("POST", "/echo")
    w = writer(handle)
    await w(200, b"x")
`,
			expectedError: "await not supported for w",
		},
		{
			name: "program call requires await",
			input: `async def test() -> None:
    x: int = child_ret()
    _ = x
`,
			expectedError: "child_ret requires await",
		},
		{
			name: "impure call requires await",
			input: `async def test() -> None:
    impure_log("hi")
`,
			expectedError: "impure_log requires await",
		},
		{
			name: "pure call does not support await",
			input: `async def test() -> None:
    x: int = await pure_add(1, 2)
    _ = x
`,
			expectedError: "await not supported for pure_add",
		},
		{
			name: "cannot spawn non-program function",
			input: `async def test() -> None:
    dpslio.create_task(sleep(1.0))
`,
			expectedError: "cannot spawn sleep, only flow functions can be spawned with create_task",
		},
		{
			name: "create_task function not defined",
			input: `async def test() -> None:
    dpslio.create_task(not_a_func())
`,
			expectedError: "not_a_func is not defined",
		},
		{
			name: "send type mismatch",
			input: `async def test() -> None:
    q: dpslio.Queue[int] = dpslio.Queue[int]()
    await q.put("hello")
`,
			expectedError: "send type str does not match channel element type int",
		},
		{
			name: "add on non-existent symbol",
			input: `async def test() -> None:
    unknown_wg.add(1)
`,
			expectedError: "symbol unknown_wg does not exist",
		},
		{
			name: "add on non-waitgroup type",
			input: `async def test() -> None:
    x: int = 0
    x.add(1)
`,
			expectedError: "expected ds.WgRef type for add() but got int",
		},
		{
			name: "add argument not int",
			input: `async def test() -> None:
    wg: dpslio.WaitGroup = dpslio.WaitGroup()
    wg.add("hello")
`,
			expectedError: "expected int type for add() argument but got str",
		},
		{
			name: "wait on non-existent symbol",
			input: `async def test() -> None:
    await unknown_wg.wait()
`,
			expectedError: "symbol unknown_wg does not exist",
		},
		{
			name: "wait on non-waitgroup type",
			input: `async def test() -> None:
    x: int = 0
    await x.wait()
`,
			expectedError: "expected ds.WgRef type for wait() but got int",
		},
		{
			name: "done on non-existent symbol",
			input: `async def test() -> None:
    await unknown_wg.done()
`,
			expectedError: "symbol unknown_wg does not exist",
		},
		{
			name: "done on non-waitgroup type",
			input: `async def test() -> None:
    x: int = 0
    await x.done()
`,
			expectedError: "expected ds.WgRef type for done() but got int",
		},
	}

	runTestTable(t, tests, runTranspilerErrorTest)
}
