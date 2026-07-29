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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func BasicStatements() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (42)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("y", (10)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("x", (5)) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
		ds.Ret(8, func(ctx ds.Context) { ctx.SetVar("__return_0__", (ds.GetVar[int](ctx, "y"))) }),
	), <input>, "BasicStatements")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func ArithmeticExpressions() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (1)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("y", (2)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("a", (3)) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("b", (4)) }),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("n", (5)) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("flag", (false)) }),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (((ds.GetVar[int](ctx, "x")) + (ds.GetVar[int](ctx, "y"))))) }),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("_", (((ds.GetVar[int](ctx, "a")) * (ds.GetVar[int](ctx, "b"))))) }),
		ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("_", (((ds.GetVar[int](ctx, "n")) % (2)))) }),
		ds.Sync(13, func(ctx ds.Context) { ctx.SetVar("_", ((!(ds.GetVar[bool](ctx, "flag"))))) }),
		ds.Sync(14, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "n"))) }),
		ds.Sync(15, func(ctx ds.Context) { ctx.SetVar("_", (42)) }),
		ds.Sync(16, func(ctx ds.Context) { ctx.SetVar("_", ("hello")) }),
		ds.Sync(17, func(ctx ds.Context) { ctx.SetVar("_", (true)) }),
	), <input>, "ArithmeticExpressions")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func SliceLiterals() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("y", (20)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("_", ([]int{1, 2, 3})) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("_", ([]string{"hello", "world"})) }),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("_", ([]bool{true, false})) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("_", ([]int{ds.GetVar[int](ctx, "x"), ds.GetVar[int](ctx, "y"), 42})) }),
	), <input>, "SliceLiterals")
}
`,
		},
		{
			name: "function calls",
			input: `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func EffectFunctions() {
	var data []byte
	var err error
	data = prelude.HttpListen("GET", "http://example.com")
	data, err = prelude.HttpRequest("POST", "http://api.com", nil, data)
	_ = data
	_ = err
	prelude.Sleep(5 * time.Second)
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)
func EffectFunctions() ds.ProgramBlock {
	return ds.Program(ds.Body(8,
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("data", (nil)) }),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("err", ((*string)(nil))) }),
		prelude.HttpListenImpl(11, func(ctx ds.Context) string { return "GET" }, func(ctx ds.Context) string { return "http://example.com" }, func(ctx ds.Context, value0 []byte) { ctx.SetVar("__temp_27_0__", (value0)) }),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_27_0__"))) }),
		prelude.HttpRequestImpl(12, func(ctx ds.Context) string { return "POST" }, func(ctx ds.Context) string { return "http://api.com" }, func(ctx ds.Context) map[string]string { return nil }, func(ctx ds.Context) []byte { return ds.GetVar[[]byte](ctx, "data") }, func(ctx ds.Context, value0 []byte, value1 *string) { ctx.SetVar("__temp_43_0__", (value0)); ctx.SetVar("__temp_43_1__", (value1)) }),
		ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_43_0__"))) }),
		ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__temp_43_1__"))) }),
		ds.Sync(13, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[[]byte](ctx, "data"))) }),
		ds.Sync(14, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetError(ctx, "err"))) }),
		prelude.SleepImpl(15, func(ctx ds.Context) time.Duration { return ((5) * (time.Second)) }),
	), <input>, "EffectFunctions")
}
`,
		},
		{
			name: "http listen excl write response",
			input: `package main

import "github.com/RainingComputers/deepslate/prelude"

func EchoExcl() {
	data, w := prelude.HttpListenExcl("POST", "/echo")
	w(201, data)
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/prelude"
)
func EchoExcl() ds.ProgramBlock {
	return ds.Program(ds.Body(5,
		prelude.HttpListenExclImpl(6, func(ctx ds.Context) string { return "POST" }, func(ctx ds.Context) string { return "/echo" }, func(ctx ds.Context, value0 []byte, value1 ds.WriteRespFuncRef) { ctx.SetVar("__temp_16_0__", (value0)); ctx.SetVolatileVar("__temp_16_1__", (value1)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_16_0__"))) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVolatileVar("w", (ds.GetVolatileVar[ds.WriteRespFuncRef](ctx, "__temp_16_1__"))) }),
		ds.Sync(7, func(ctx ds.Context) { ds.GetVolatileVar[ds.WriteRespFuncRef](ctx, "w")(201, ds.GetVar[[]byte](ctx, "data")) }),
	), <input>, "EchoExcl")
}
`,
		},
		{
			name: "http listen with timeout",
			input: `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutListen() {
	data, err := prelude.HttpListenWithTimeout("POST", "/listen", 5*time.Second)
	_ = data
	_ = err
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)
func TimeoutListen() ds.ProgramBlock {
	return ds.Program(ds.Body(8,
		prelude.HttpListenWithTimeoutImpl(9, func(ctx ds.Context) string { return "POST" }, func(ctx ds.Context) string { return "/listen" }, func(ctx ds.Context) time.Duration { return ((5) * (time.Second)) }, func(ctx ds.Context, value0 []byte, value1 *string) { ctx.SetVar("__temp_21_0__", (value0)); ctx.SetVar("__temp_21_1__", (value1)) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_21_0__"))) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__temp_21_1__"))) }),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[[]byte](ctx, "data"))) }),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetError(ctx, "err"))) }),
	), <input>, "TimeoutListen")
}
`,
		},
		{
			name: "http listen excl with timeout",
			input: `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutExcl() {
	data, w, err := prelude.HttpListenExclWithTimeout("POST", "/excl", 5*time.Second)
	_ = data
	_ = w
	_ = err
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)
func TimeoutExcl() ds.ProgramBlock {
	return ds.Program(ds.Body(8,
		prelude.HttpListenExclWithTimeoutImpl(9, func(ctx ds.Context) string { return "POST" }, func(ctx ds.Context) string { return "/excl" }, func(ctx ds.Context) time.Duration { return ((5) * (time.Second)) }, func(ctx ds.Context, value0 []byte, value1 ds.WriteRespFuncRef, value2 *string) { ctx.SetVar("__temp_23_0__", (value0)); ctx.SetVolatileVar("__temp_23_1__", (value1)); ctx.SetVar("__temp_23_2__", (value2)) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_23_0__"))) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVolatileVar("w", (ds.GetVolatileVar[ds.WriteRespFuncRef](ctx, "__temp_23_1__"))) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__temp_23_2__"))) }),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[[]byte](ctx, "data"))) }),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVolatileVar("_", (ds.GetVolatileVar[ds.WriteRespFuncRef](ctx, "w"))) }),
		ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetError(ctx, "err"))) }),
	), <input>, "TimeoutExcl")
}
`,
		},
		{
			name: "json marshal and unmarshal",
			input: `package main

import "github.com/RainingComputers/deepslate/prelude"

func JsonFunctions() {
	var data []byte
	var err error
	data, err = prelude.JsonMarshal(42)
	result, err := prelude.JsonUnmarshal[[]int](data)
	_ = result
	_ = err
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/prelude"
)
func JsonFunctions() ds.ProgramBlock {
	return ds.Program(ds.Body(5,
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("data", (nil)) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("err", ((*string)(nil))) }),
		prelude.JsonMarshalImpl(8, func(ctx ds.Context) any { return 42 }, func(ctx ds.Context, value0 []byte, value1 *string) { ctx.SetVar("__temp_24_0__", (value0)); ctx.SetVar("__temp_24_1__", (value1)) }),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("data", (ds.GetVar[[]byte](ctx, "__temp_24_0__"))) }),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__temp_24_1__"))) }),
		prelude.JsonUnmarshalImpl[[]int](9, func(ctx ds.Context) []byte { return ds.GetVar[[]byte](ctx, "data") }, func(ctx ds.Context, value0 []int, value1 *string) { ctx.SetVar("__temp_34_0__", (value0)); ctx.SetVar("__temp_34_1__", (value1)) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("result", (ds.GetVar[[]int](ctx, "__temp_34_0__"))) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__temp_34_1__"))) }),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[[]int](ctx, "result"))) }),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetError(ctx, "err"))) }),
	), <input>, "JsonFunctions")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func IfWithoutElse() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("flag", (true)) }),
		ds.If(6, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "flag") }, ds.Body(6,
			ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("x", (20)) }),
		), ds.Body(6, ds.Pass(6))),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "IfWithoutElse")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func IfWithElse() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("flag", (true)) }),
		ds.If(6, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "flag") }, ds.Body(6,
			ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("x", (20)) }),
		), ds.Body(8,
			ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("x", (30)) }),
		)),
		ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "IfWithElse")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func IfElseIf() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("a", (true)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("b", (false)) }),
		ds.If(7, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "a") }, ds.Body(7,
			ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("x", (20)) }),
		), ds.Body(9,
			ds.If(9, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "b") }, ds.Body(9,
				ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("x", (30)) }),
			), ds.Body(11,
				ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		ds.Sync(14, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "IfElseIf")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func NestedIf() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("a", (true)) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("b", (false)) }),
		ds.If(7, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "a") }, ds.Body(7,
			ds.If(8, func(ctx ds.Context) bool { return ds.GetVar[bool](ctx, "b") }, ds.Body(8,
				ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("x", (20)) }),
			), ds.Body(10,
				ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("x", (30)) }),
			)),
		), ds.Body(7, ds.Pass(7))),
		ds.Sync(14, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "NestedIf")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func SwitchStatement() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.If(6, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "x")) == (1)) }, ds.Body(6,
			ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("x", (20)) }),
		), ds.Body(8,
			ds.If(8, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "x")) == (2)) }, ds.Body(8,
				ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("x", (30)) }),
			), ds.Body(10,
				ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		ds.Sync(13, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "SwitchStatement")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func NestedSwitch() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("y", (20)) }),
		ds.If(7, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "x")) == (1)) }, ds.Body(7,
			ds.If(9, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "y")) == (10)) }, ds.Body(9,
				ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("x", (100)) }),
			), ds.Body(11,
				ds.If(11, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "y")) == (20)) }, ds.Body(11,
					ds.Sync(12, func(ctx ds.Context) { ctx.SetVar("x", (200)) }),
				), ds.Body(8, ds.Pass(8))),
			)),
		), ds.Body(14,
			ds.If(14, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "x")) == (2)) }, ds.Body(14,
				ds.Sync(15, func(ctx ds.Context) { ctx.SetVar("x", (30)) }),
			), ds.Body(6, ds.Pass(6))),
		)),
		ds.Sync(17, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "NestedSwitch")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func ForWithCondition() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (0)) }),
		ds.BodyLabeled(5, "__label_13__",
			ds.If(5, func(ctx ds.Context) bool { return ((ds.GetVar[int](ctx, "x")) < (3)) }, ds.Body(5,
				ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("x", (((ds.GetVar[int](ctx, "x")) + (1)))) }),
				ds.Goto(5, "__label_13__"),
			), ds.Body(5, ds.Pass(5))),
		),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "ForWithCondition")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func RangeSingleVar() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("nums", ([]int{1, 2, 3})) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("sum", (0)) }),
		ds.Body(6,
			ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", (0)) }),
			ds.BodyLabeled(6, "__label_29__",
				ds.If(6, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "i") < len(ds.GetVar[[]int](ctx, "nums"))) }, ds.Body(6,
					ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("sum", (((ds.GetVar[int](ctx, "sum")) + (ds.GetVar[int](ctx, "i"))))) }),
					ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", ((ds.GetVar[int](ctx, "i") + 1))) }),
					ds.Goto(6, "__label_29__"),
				), ds.Body(6, ds.Pass(6))),
			),
		),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "sum"))) }),
	), <input>, "RangeSingleVar")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func RangeTwoVars() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("nums", ([]int{10, 20, 30})) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("sum", (0)) }),
		ds.Body(6,
			ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", (0)) }),
			ds.BodyLabeled(6, "__label_29__",
				ds.If(6, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "i") < len(ds.GetVar[[]int](ctx, "nums"))) }, ds.Body(6,
					ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("v", (ds.GetVar[[]int](ctx, "nums")[ds.GetVar[int](ctx, "i")])) }),
					ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "i"))) }),
					ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("sum", (((ds.GetVar[int](ctx, "sum")) + (ds.GetVar[int](ctx, "v"))))) }),
					ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", ((ds.GetVar[int](ctx, "i") + 1))) }),
					ds.Goto(6, "__label_29__"),
				), ds.Body(6, ds.Pass(6))),
			),
		),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "sum"))) }),
	), <input>, "RangeTwoVars")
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
	ds "github.com/RainingComputers/deepslate/pkg"
)
func NestedRangeLoops() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("grid", ([][]int{[]int{1, 2}, []int{3, 4}})) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("sum", (0)) }),
		ds.Body(6,
			ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", (0)) }),
			ds.BodyLabeled(6, "__label_45__",
				ds.If(6, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "i") < len(ds.GetVar[[][]int](ctx, "grid"))) }, ds.Body(6,
					ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("row", (ds.GetVar[[][]int](ctx, "grid")[ds.GetVar[int](ctx, "i")])) }),
					ds.Body(7,
						ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("j", (0)) }),
						ds.BodyLabeled(7, "__label_53__",
							ds.If(7, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "j") < len(ds.GetVar[[]int](ctx, "row"))) }, ds.Body(7,
								ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("val", (ds.GetVar[[]int](ctx, "row")[ds.GetVar[int](ctx, "j")])) }),
								ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "i"))) }),
								ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "j"))) }),
								ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("sum", (((ds.GetVar[int](ctx, "sum")) + (ds.GetVar[int](ctx, "val"))))) }),
								ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("j", ((ds.GetVar[int](ctx, "j") + 1))) }),
								ds.Goto(7, "__label_53__"),
							), ds.Body(7, ds.Pass(7))),
						),
					),
					ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("i", ((ds.GetVar[int](ctx, "i") + 1))) }),
					ds.Goto(6, "__label_45__"),
				), ds.Body(6, ds.Pass(6))),
			),
		),
		ds.Sync(13, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "sum"))) }),
	), <input>, "NestedRangeLoops")
}
`,
		},
		{
			name: "map literal",
			input: `package main

func MapLiterals() {
	var x int = 10
	_ = map[string]int{"a": 1, "b": 2}
	_ = map[string]int{}
	var m map[string]int
	m = map[string]int{"key": x}
	_ = m
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func MapLiterals() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("_", (map[string]int{"a": 1, "b": 2})) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("_", (map[string]int{})) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("m", (nil)) }),
		ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("m", (map[string]int{"key": ds.GetVar[int](ctx, "x")})) }),
		ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[map[string]int](ctx, "m"))) }),
	), <input>, "MapLiterals")
}
`,
		},
		{
			name: "flow with params",
			input: `package main

func GreetSpec(name string, count int) {
	_ = name
	_ = count
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func Greet() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(1, func(ctx ds.Context) { ctx.SetVar("name", (ds.GetVar[string](ctx, "name"))) }),
		ds.Sync(1, func(ctx ds.Context) { ctx.SetVar("count", (ds.GetVar[int](ctx, "count"))) }),
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[string](ctx, "name"))) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "count"))) }),
	), <input>, "Greet")
}
`,
		},
		{
			name: "function name with Spec suffix",
			input: `package main

func fooSpec() {
}

func barSpec() int {
	return 42
}

func baz() {
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func foo() ds.ProgramBlock {
	return ds.Program(ds.Body(3, ds.Pass(3)), <input>, "foo")
}
func bar() ds.ProgramBlock {
	return ds.Program(ds.Body(6,
		ds.Ret(7, func(ctx ds.Context) { ctx.SetVar("__return_0__", (42)) }),
	), <input>, "bar")
}
func baz() ds.ProgramBlock {
	return ds.Program(ds.Body(10, ds.Pass(10)), <input>, "baz")
}
`,
		},
		{
			name: "return without expression",
			input: `package main

func VoidReturn() {
	var x int = 10
	_ = x
	return
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func VoidReturn() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Sync(4, func(ctx ds.Context) { ctx.SetVar("x", (10)) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
		ds.Ret(6, func(ctx ds.Context) {  }),
	), <input>, "VoidReturn")
}
`,
		},
		{
			name: "channel operations",
			input: `package main

func ChanOps() {
	ch := make(chan int)
	ch <- 42
	x := (<-ch)
	_ = x
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func ChanOps() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Chan(4, func(ctx ds.Context, id string) { ctx.SetVar("ch", id) }),
		ds.Send(5, func(ctx ds.Context) string { return ds.GetVar[ds.ChanRef[int]](ctx, "ch") }, func(ctx ds.Context) any { return 42 }),
		ds.Recv[int](6, func(ctx ds.Context) string { return ds.GetVar[ds.ChanRef[int]](ctx, "ch") }, func(ctx ds.Context, v int) { ctx.SetVar("__temp_21_0__", v) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("x", (ds.GetVar[int](ctx, "__temp_21_0__"))) }),
		ds.Sync(7, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "x"))) }),
	), <input>, "ChanOps")
}
`,
		},
		{
			name: "waitgroup and mutex operations",
			input: `package main

import "sync"

func WaitGroupMutexOps() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	wg.Add(1)
	wg.Done()
	wg.Wait()
	mu.Lock()
	mu.Unlock()
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func WaitGroupMutexOps() ds.ProgramBlock {
	return ds.Program(ds.Body(5,
		ds.WaitGroup(6, func(ctx ds.Context) int { return 0 }, func(ctx ds.Context, id string) { ctx.SetVar("wg", id) }),
		ds.MutexCreate(7, func(ctx ds.Context, id string) { ctx.SetVar("mu", id) }),
		ds.WaitGroupAdd(8, func(ctx ds.Context) string { return ds.GetVar[ds.WgRef](ctx, "wg") }, func(ctx ds.Context) int { return 1 }),
		ds.Done(9, func(ctx ds.Context) string { return ds.GetVar[ds.WgRef](ctx, "wg") }),
		ds.Wait(10, func(ctx ds.Context) string { return ds.GetVar[ds.WgRef](ctx, "wg") }),
		ds.Acquire(11, func(ctx ds.Context) string { return ds.GetVar[ds.MutexRef](ctx, "mu") }),
		ds.Release(12, func(ctx ds.Context) string { return ds.GetVar[ds.MutexRef](ctx, "mu") }),
	), <input>, "WaitGroupMutexOps")
}
`,
		},
		{
			name: "select statement with assignment",
			input: `package main

func SelectStmt() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	var result int = 0
	select {
	case x := <-ch1:
		result = x
	case y := <-ch2:
		result = y
	}
	_ = result
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func SelectStmt() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Chan(4, func(ctx ds.Context, id string) { ctx.SetVar("ch1", id) }),
		ds.Chan(5, func(ctx ds.Context, id string) { ctx.SetVar("ch2", id) }),
		ds.Sync(6, func(ctx ds.Context) { ctx.SetVar("result", (0)) }),
		ds.RecvAny(7, []func(ds.Context) string{func(ctx ds.Context) string { return ds.GetVar[ds.ChanRef[int]](ctx, "ch1") }, func(ctx ds.Context) string { return ds.GetVar[ds.ChanRef[int]](ctx, "ch2") }}, func(ctx ds.Context, data []byte, idx int) { ctx.SetVar("__select_27_data__", data); ctx.SetVar("__select_27_idx__", idx) }, false),
		ds.If(8, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "__select_27_idx__") == 0) }, ds.Body(8,
			ds.Deser[int](8, func(ctx ds.Context) []byte { return ds.GetVar[[]byte](ctx, "__select_27_data__") }, func(ctx ds.Context, v int) { ctx.SetVar("x", v) }),
			ds.Sync(9, func(ctx ds.Context) { ctx.SetVar("result", (ds.GetVar[int](ctx, "x"))) }),
		), ds.Body(10,
			ds.If(10, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "__select_27_idx__") == 1) }, ds.Body(10,
				ds.Deser[int](10, func(ctx ds.Context) []byte { return ds.GetVar[[]byte](ctx, "__select_27_data__") }, func(ctx ds.Context, v int) { ctx.SetVar("y", v) }),
				ds.Sync(11, func(ctx ds.Context) { ctx.SetVar("result", (ds.GetVar[int](ctx, "y"))) }),
			), ds.Body(7, ds.Pass(7))),
		)),
		ds.Sync(13, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "result"))) }),
	), <input>, "SelectStmt")
}
`,
		},
		{
			name: "select statement without assignment",
			input: `package main

func SelectNoAssign() {
	var ch chan int
	var result int = 0
	select {
	case <-ch:
		result = 1
	}
	_ = result
}
`,
			want: `package main
import (
	ds "github.com/RainingComputers/deepslate/pkg"
)
func SelectNoAssign() ds.ProgramBlock {
	return ds.Program(ds.Body(3,
		ds.Chan(4, func(ctx ds.Context, id string) { ctx.SetVar("ch", id) }),
		ds.Sync(5, func(ctx ds.Context) { ctx.SetVar("result", (0)) }),
		ds.RecvAny(6, []func(ds.Context) string{func(ctx ds.Context) string { return ds.GetVar[ds.ChanRef[int]](ctx, "ch") }}, func(ctx ds.Context, data []byte, idx int) { ctx.SetVar("__select_17_data__", data); ctx.SetVar("__select_17_idx__", idx) }, false),
		ds.If(7, func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "__select_17_idx__") == 0) }, ds.Body(7,
			ds.Sync(8, func(ctx ds.Context) { ctx.SetVar("result", (1)) }),
		), ds.Body(6, ds.Pass(6))),
		ds.Sync(10, func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "result"))) }),
	), <input>, "SelectNoAssign")
}
`,
		},
	}

	runTestTable(t, tests, runTranspilerTest)
}

func TestTranspileErrors(t *testing.T) {
	tests := []transpileErrorTestCase{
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
import "github.com/RainingComputers/deepslate/prelude"
func RhsNoValue() {
	x := prelude.Sleep(5 * time.Second)
}
`,
			expectedError: "rhs has no value",
		},
		{
			name: "rhs has no value - assign",
			input: `package main
import "github.com/RainingComputers/deepslate/prelude"
func AssignNoValue() {
	var x int
	x = prelude.Sleep(5 * time.Second)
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
			name: "symbol does not exist",
			input: `package main
func SymbolNotExist() {
	_ = unknownVar
}
`,
			expectedError: "symbol unknownVar does not exist",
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
			name: "function symbol not found",
			input: `package main
func CustomFuncCall() {
	customFunc()
}
`,
			expectedError: "symbol not found",
		},
		{
			name: "package not found",
			input: `package main
func PackageNotFound() {
	unknown.Foo()
}
`,
			expectedError: "package not found",
		},
		{
			name: "symbol not found in package",
			input: `package main
import "github.com/RainingComputers/deepslate/prelude"
func SymbolNotFound() {
	prelude.UnknownFunc()
}
`,
			expectedError: "symbol not found",
		},
		{
			name: "map literal key type mismatch",
			input: `package main
func MapKeyMismatch() {
	_ = map[string]int{42: 1}
}
`,
			expectedError: "type int on key does not match map key type string",
		},
		{
			name: "map literal value type mismatch",
			input: `package main
func MapValueMismatch() {
	_ = map[string]int{"a": "hello"}
}
`,
			expectedError: "type string on value does not match map value type int",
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
import "github.com/RainingComputers/deepslate/prelude"
func FuncArgCount() {
	data, err := prelude.HttpListen("GET")
}
`,
			expectedError: "HttpListen requires 2 argument(s)",
		},
		{
			name: "function argument type mismatch",
			input: `package main
import "github.com/RainingComputers/deepslate/prelude"
func FuncArgType() {
	data, err := prelude.HttpListen(42, "http://example.com")
}
`,
			expectedError: "HttpListen argument 1 expects type string but got int",
		},
		{
			name: "write resp func ref held across await",
			input: `package main
import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)
func WriteRespHeld() {
	data, w := prelude.HttpListenExcl("POST", "/echo")

	prelude.Sleep(1 * time.Second)
	w(200, data)
}
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "write resp func ref held across select",
			input: `package main

import "github.com/RainingComputers/deepslate/prelude"

func WriteRespSelect() {
	ch := make(chan int)

	data, w := prelude.HttpListenExcl("POST", "/echo")

	select {
	case v := <-ch:
		_ = v
		w(200, data)
	}
}
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "write resp func ref held across await in loop",
			input: `package main
import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)
func WriteRespHeldLoop() {
	data, w := prelude.HttpListenExcl("POST", "/echo")

	for {
		w(200, data)
		prelude.Sleep(1 * time.Second)
	}
}
`,
			expectedError: "cannot hold w across await point",
		},
		{
			name: "return without value in function with return type",
			input: `package main
func ReturnMissing() int {
	return
}
`,
			expectedError: "return without value in function with return type int",
		},
		{
			name: "direct import of runtime package is not allowed",
			input: `package main
import "github.com/RainingComputers/deepslate/pkg"
func Foo() {
}
`,
			expectedError: "direct import of runtime package is not allowed",
		},
	}

	runTestTable(t, tests, runTranspilerErrorTest)
}
