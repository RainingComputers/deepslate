package dupher_test

import (
	"testing"
)

func TestTranspiler(t *testing.T) {
	tests := []transpileTestCase{
		{
			name: "program skeleton",
			input: `package main
`,
			want: `package main
`,
		},
		{
			name: "basic statements",
			input: `package main

func BasicStatements() int {
	var x int = 42
	y := 10
	x = 5
	_ = x
	return y
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func BasicStatements() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (42)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("y", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (5)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
		du.Ret(func(ctx du.Context) { ctx.SetVar("__return__", (du.GetVar[int](ctx, "y"))) }),
	))
}
`,
		},
		{
			name: "expr statements",
			input: `package main

func ArithmeticExpressions() {
	var x int = 1
	var y int = 2
	var a int = 3
	var b int = 4
	var n int = 5
	var flag bool = false
	_ = x + y
	_ = a * b
	_ = n % 2
	_ = !flag
	_ = n
	_ = 42
	_ = "hello"
	_ = true
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func ArithmeticExpressions() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (1)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("y", (2)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("a", (3)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("b", (4)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("n", (5)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("flag", (false)) }),
		du.Sync(func(ctx du.Context) {
			ctx.SetVar("_", (((du.GetVar[int](ctx, "x")) + (du.GetVar[int](ctx, "y")))))
		}),
		du.Sync(func(ctx du.Context) {
			ctx.SetVar("_", (((du.GetVar[int](ctx, "a")) * (du.GetVar[int](ctx, "b")))))
		}),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (((du.GetVar[int](ctx, "n")) % (2)))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", ((!(du.GetVar[bool](ctx, "flag"))))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "n"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (42)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", ("hello")) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (true)) }),
	))
}
`,
		},
		{
			name: "slice literal",
			input: `package main

func SliceLiterals() {
	var x int = 10
	var y int = 20
	_ = []int{1, 2, 3}
	_ = []string{"hello", "world"}
	_ = []bool{true, false}
	_ = []int{x, y, 42}
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func SliceLiterals() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("y", (20)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", ([]int{1, 2, 3})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", ([]string{"hello", "world"})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", ([]bool{true, false})) }),
		du.Sync(func(ctx du.Context) {
			ctx.SetVar("_", ([]int{
				du.GetVar[int](ctx, "x"),
				du.GetVar[int](ctx, "y"),
				42,
			}))
		}),
	))
}
`,
		},
		{
			name: "function calls",
			input: `package main

func EffectFunctions() {
	var data []byte
	var err error
	data, err = HttpListen("GET", "http://example.com")
	data, err = HttpRequest("POST", "http://api.com", nil, data)
	_ = data
	_ = err
	Sleep(5 * time.Second)
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func EffectFunctions() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("data", (nil)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", ((*string)(nil))) }),
		du.HttpListen(func(ctx du.Context) string { return "GET" }, func(ctx du.Context) string { return "http://example.com" }, func(ctx du.Context, value0 []byte, value1 *string) { ctx.SetVar("__return_20_0__", (value0)); ctx.SetVar("__return_20_1__", (value1)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("data", (du.GetVar[[]byte](ctx, "__return_20_0__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", (du.GetError(ctx, "__return_20_1__"))) }),
		du.HttpRequest(func(ctx du.Context) string { return "POST" }, func(ctx du.Context) string { return "http://api.com" }, func(ctx du.Context) map[string]string { return nil }, func(ctx du.Context) []byte { return du.GetVar[[]byte](ctx, "data") }, func(ctx du.Context, value0 []byte, value1 *string) { ctx.SetVar("__return_34_0__", (value0)); ctx.SetVar("__return_34_1__", (value1)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("data", (du.GetVar[[]byte](ctx, "__return_34_0__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", (du.GetError(ctx, "__return_34_1__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[[]byte](ctx, "data"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetError(ctx, "err"))) }),
		du.Sleep(func(ctx du.Context) time.Duration { return ((5) * (time.Second)) }),
	))
}
`,
		},
		{
			name: "json marshal and unmarshal",
			input: `package main

func JsonOperations() {
	var data []int = []int{1, 2, 3}
	var bytes []byte
	var err error
	bytes, err = JsonMarshal(data)
	_ = bytes
	var numbers []int
	numbers, err = JsonUnmarshal[[]int](bytes)
	_ = numbers
	_ = err
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func JsonOperations() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("data", ([]int{1, 2, 3})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("bytes", (nil)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", ((*string)(nil))) }),
		du.JsonMarshal(func(ctx du.Context) any { return du.GetVar[[]int](ctx, "data") }, func(ctx du.Context, value0 []byte, value1 *string) { ctx.SetVar("__return_36_0__", (value0)); ctx.SetVar("__return_36_1__", (value1)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("bytes", (du.GetVar[[]byte](ctx, "__return_36_0__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", (du.GetError(ctx, "__return_36_1__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[[]byte](ctx, "bytes"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("numbers", (nil)) }),
		du.JsonUnmarshal[[]int](func(ctx du.Context) []byte { return du.GetVar[[]byte](ctx, "bytes") }, func(ctx du.Context, value0 []int, value1 *string) { ctx.SetVar("__return_52_0__", (value0)); ctx.SetVar("__return_52_1__", (value1)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("numbers", (du.GetVar[[]int](ctx, "__return_52_0__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("err", (du.GetError(ctx, "__return_52_1__"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[[]int](ctx, "numbers"))) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetError(ctx, "err"))) }),
	))
}
`,
		},
		{
			name: "if statement without else",
			input: `package main

func IfWithoutElse() {
	var x int = 10
	var flag bool = true
	if flag {
		x = 20
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func IfWithoutElse() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("flag", (true)) }),
		du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "flag") }, du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("x", (20)) }),
		), du.Body(du.Pass())),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "if statement with else",
			input: `package main

func IfWithElse() {
	var x int = 10
	var flag bool = true
	if flag {
		x = 20
	} else {
		x = 30
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func IfWithElse() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("flag", (true)) }),
		du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "flag") }, du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("x", (20)) }),
		), du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("x", (30)) }),
		)),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "if statement with else if",
			input: `package main

func IfElseIf() {
	var x int = 10
	var a bool = true
	var b bool = false
	if a {
		x = 20
	} else if b {
		x = 30
	} else {
		x = 40
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func IfElseIf() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("a", (true)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("b", (false)) }),
		du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "a") }, du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("x", (20)) }),
		), du.Body(
			du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "b") }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (30)) }),
			), du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "nested if statement",
			input: `package main

func NestedIf() {
	var x int = 10
	var a bool = true
	var b bool = false
	if a {
		if b {
			x = 20
		} else {
			x = 30
		}
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func NestedIf() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("a", (true)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("b", (false)) }),
		du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "a") }, du.Body(
			du.If(func(ctx du.Context) bool { return du.GetVar[bool](ctx, "b") }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (20)) }),
			), du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (30)) }),
			)),
		), du.Body(du.Pass())),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "switch statement",
			input: `package main

func SwitchStatement() {
	var x int = 10
	switch x {
	case 1:
		x = 20
	case 2:
		x = 30
	default:
		x = 40
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func SwitchStatement() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "x")) == (1)) }, du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("x", (20)) }),
		), du.Body(
			du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "x")) == (2)) }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (30)) }),
			), du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "nested switch statement",
			input: `package main

func NestedSwitch() {
	var x int = 10
	var y int = 20
	switch x {
	case 1:
		switch y {
		case 10:
			x = 100
		case 20:
			x = 200
		}
	case 2:
		x = 30
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func NestedSwitch() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (10)) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("y", (20)) }),
		du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "x")) == (1)) }, du.Body(
			du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "y")) == (10)) }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (100)) }),
			), du.Body(
				du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "y")) == (20)) }, du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", (200)) }),
				), du.Body(du.Pass())),
			)),
		), du.Body(
			du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "x")) == (2)) }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (30)) }),
			), du.Body(du.Pass())),
		)),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "for loop with condition",
			input: `package main

func ForWithCondition() {
	var x int = 0
	for x < 3 {
		x = x + 1
	}
	_ = x
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func ForWithCondition() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("x", (0)) }),
		du.BodyLabeled("__label_13__",
			du.If(func(ctx du.Context) bool { return ((du.GetVar[int](ctx, "x")) < (3)) }, du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", (((du.GetVar[int](ctx, "x")) + (1)))) }),
				du.Goto("__label_13__"),
			), du.Body(du.Pass())),
		),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "x"))) }),
	))
}
`,
		},
		{
			name: "for range with single variable",
			input: `package main

func RangeSingleVar() {
	var nums []int = []int{1, 2, 3}
	var sum int = 0
	for i := range nums {
		sum = sum + i
	}
	_ = sum
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func RangeSingleVar() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("nums", ([]int{1, 2, 3})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (0)) }),
		du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("i", (0)) }),
			du.BodyLabeled("__label_29__",
				du.If(func(ctx du.Context) bool { return (du.GetVar[int](ctx, "i") < len(du.GetVar[[]int](ctx, "nums"))) }, du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (((du.GetVar[int](ctx, "sum")) + (du.GetVar[int](ctx, "i"))))) }),
					du.Sync(func(ctx du.Context) { ctx.SetVar("i", ((du.GetVar[int](ctx, "i") + 1))) }),
					du.Goto("__label_29__"),
				), du.Body(du.Pass())),
			),
		),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "sum"))) }),
	))
}
`,
		},
		{
			name: "for range with two variables",
			input: `package main

func RangeTwoVars() {
	var nums []int = []int{10, 20, 30}
	var sum int = 0
	for i, v := range nums {
		_ = i
		sum = sum + v
	}
	_ = sum
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func RangeTwoVars() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("nums", ([]int{10, 20, 30})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (0)) }),
		du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("i", (0)) }),
			du.BodyLabeled("__label_29__",
				du.If(func(ctx du.Context) bool { return (du.GetVar[int](ctx, "i") < len(du.GetVar[[]int](ctx, "nums"))) }, du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("v", (du.GetVar[[]int](ctx, "nums")[du.GetVar[int](ctx, "i")])) }),
					du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "i"))) }),
					du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (((du.GetVar[int](ctx, "sum")) + (du.GetVar[int](ctx, "v"))))) }),
					du.Sync(func(ctx du.Context) { ctx.SetVar("i", ((du.GetVar[int](ctx, "i") + 1))) }),
					du.Goto("__label_29__"),
				), du.Body(du.Pass())),
			),
		),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "sum"))) }),
	))
}
`,
		},
		{
			name: "nested for range loops",
			input: `package main

func NestedRangeLoops() {
	var grid [][]int = [][]int{[]int{1, 2}, []int{3, 4}}
	var sum int = 0
	for i, row := range grid {
		for j, val := range row {
			_ = i
			_ = j
			sum = sum + val
		}
	}
	_ = sum
}
`,
			want: `package main
import (
	du "github.com/RainingComputers/dupher/pkg"
)
func NestedRangeLoops() du.ProgramBlock {
	return du.Program(du.Body(
		du.Sync(func(ctx du.Context) { ctx.SetVar("grid", ([][]int{[]int{1, 2}, []int{3, 4}})) }),
		du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (0)) }),
		du.Body(
			du.Sync(func(ctx du.Context) { ctx.SetVar("i", (0)) }),
			du.BodyLabeled("__label_45__",
				du.If(func(ctx du.Context) bool { return (du.GetVar[int](ctx, "i") < len(du.GetVar[[][]int](ctx, "grid"))) }, du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("row", (du.GetVar[[][]int](ctx, "grid")[du.GetVar[int](ctx, "i")])) }),
					du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("j", (0)) }),
						du.BodyLabeled("__label_53__",
							du.If(func(ctx du.Context) bool { return (du.GetVar[int](ctx, "j") < len(du.GetVar[[]int](ctx, "row"))) }, du.Body(
								du.Sync(func(ctx du.Context) { ctx.SetVar("val", (du.GetVar[[]int](ctx, "row")[du.GetVar[int](ctx, "j")])) }),
								du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "i"))) }),
								du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "j"))) }),
								du.Sync(func(ctx du.Context) { ctx.SetVar("sum", (((du.GetVar[int](ctx, "sum")) + (du.GetVar[int](ctx, "val"))))) }),
								du.Sync(func(ctx du.Context) { ctx.SetVar("j", ((du.GetVar[int](ctx, "j") + 1))) }),
								du.Goto("__label_53__"),
							), du.Body(du.Pass())),
						),
					),
					du.Sync(func(ctx du.Context) { ctx.SetVar("i", ((du.GetVar[int](ctx, "i") + 1))) }),
					du.Goto("__label_45__"),
				), du.Body(du.Pass())),
			),
		),
		du.Sync(func(ctx du.Context) { ctx.SetVar("_", (du.GetVar[int](ctx, "sum"))) }),
	))
}
`,
		},
	}

	runTestTable(t, tests, runTranspilerTest)
}

func TestTranspileErrors(t *testing.T) {
	tests := []transpileErrorTestCase{
		{
			name: "channels not implemented - ChanTypeNode",
			input: `package main
func ChanType() {
	var ch chan int
}
`,
			expectedError: "channels not implemented",
		},
		{
			name: "channels not implemented - SendStmtNode",
			input: `package main
func ChanSend() {
	var ch chan int
	ch <- 42
}
`,
			expectedError: "channels not implemented",
		},
		{
			name: "channels not implemented - SelectStmtNode",
			input: `package main
func ChanSelect() {
	var ch chan int
	select {
	case <-ch:
	}
}
`,
			expectedError: "channels not implemented",
		},
		{
			name: "type mismatch on var decl",
			input: `package main
func TypeMismatchVar() {
	var x int = "hello"
}
`,
			expectedError: "type int on lhs does not match type string on rhs",
		},
		{
			name: "rhs has no value - short var decl",
			input: `package main
func RhsNoValue() {
	x := Sleep(5 * time.Second)
}
`,
			expectedError: "rhs has no value",
		},
		{
			name: "rhs has no value - assign",
			input: `package main
func AssignNoValue() {
	var x int
	x = Sleep(5 * time.Second)
}
`,
			expectedError: "rhs has no value",
		},
		{
			name: "if condition not bool",
			input: `package main
func IfConditionNotBool() {
	if 42 {
	}
}
`,
			expectedError: "type int on expression does not match expected type bool for conditions",
		},
		{
			name: "switch case type mismatch",
			input: `package main
func SwitchCaseMismatch() {
	var x int = 10
	switch x {
	case "hello":
		x = 20
	}
}
`,
			expectedError: "type string for case does not match type int on switch tag",
		},
		{
			name: "for condition not bool",
			input: `package main
func ForConditionNotBool() {
	for 42 {
	}
}
`,
			expectedError: "type int on expression does not match expected type bool for conditions",
		},
		{
			name: "range over non-slice type",
			input: `package main
func RangeNonSlice() {
	var x int = 10
	for i := range x {
		_ = i
	}
}
`,
			expectedError: "type int cannot be used for range",
		},
		{
			name: "channels not implemented - ChanRecvNode",
			input: `package main
func ChanRecv() {
	var ch chan int
	x := <-ch
	_ = x
}
`,
			expectedError: "channels not implemented",
		},
		{
			name: "symbol does not exist",
			input: `package main
func SymbolNotExist() {
	_ = unknownVar
}
`,
			expectedError: "symbol does not exist",
		},
		{
			name: "binary expr type mismatch",
			input: `package main
func BinaryTypeMismatch() {
	_ = 42 + "hello"
}
`,
			expectedError: "type int on lhs does not match type string on rhs",
		},
		{
			name: "unary operator ! with non-bool",
			input: `package main
func UnaryBangNonBool() {
	_ = !42
}
`,
			expectedError: "type int cannot be used with operator !",
		},
		{
			name: "unary operator - with non-numeric",
			input: `package main
func UnaryMinusNonNumeric() {
	_ = -"hello"
}
`,
			expectedError: "type string cannot be used with operator -",
		},
		{
			name: "function calls not implemented",
			input: `package main
func CustomFuncCall() {
	customFunc()
}
`,
			expectedError: "function calls not implemented",
		},
		{
			name: "channels not implemented - ChanExprNode",
			input: `package main
func MakeChan() {
	ch := make(chan int)
	_ = ch
}
`,
			expectedError: "channels not implemented",
		},
		{
			name: "slice literal element type mismatch",
			input: `package main
func SliceElemMismatch() {
	_ = []int{1, 2, "hello"}
}
`,
			expectedError: "type string on element does not match slice type int",
		},
		{
			name: "function requires wrong number of arguments",
			input: `package main
func FuncArgCount() {
	_ = HttpListen("GET")
}
`,
			expectedError: "HttpListen requires 2 argument(s)",
		},
		{
			name: "function argument type mismatch",
			input: `package main
func FuncArgType() {
	_ = HttpListen(42, "http://example.com")
}
`,
			expectedError: "HttpListen argument 1 expects type string but got int",
		},
	}

	runTestTable(t, tests, runTranspilerErrorTest)
}
