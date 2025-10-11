package dupher

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTranspiler(t *testing.T) {
	tests := []TranspileTestCase{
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

func test() int {
	var x int = 42
	y := 10
	x = 5
	_ = x
	return y
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (42)) }),
		Sync(func(ctx Context) { ctx.SetVar("y", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("x", (5)) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
		Ret(func(ctx Context) { ctx.SetVar("__return__", (ctx.GetVar("y").(int))) }),
	))
}
`,
		},
		{
			name: "expr statements",
			input: `package main

func test() {
	var x int = 1
	var y int = 2
	var a int = 3
	var b int = 4
	var n int = 5
	var flag bool = false
	_ = x + y
	_ = a * b
	_ = !flag
	_ = n
	_ = 42
	_ = "hello"
	_ = true
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (1)) }),
		Sync(func(ctx Context) { ctx.SetVar("y", (2)) }),
		Sync(func(ctx Context) { ctx.SetVar("a", (3)) }),
		Sync(func(ctx Context) { ctx.SetVar("b", (4)) }),
		Sync(func(ctx Context) { ctx.SetVar("n", (5)) }),
		Sync(func(ctx Context) { ctx.SetVar("flag", (false)) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (((ctx.GetVar("x").(int)) + (ctx.GetVar("y").(int))))) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (((ctx.GetVar("a").(int)) * (ctx.GetVar("b").(int))))) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ((!(ctx.GetVar("flag").(bool))))) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("n").(int))) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (42)) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ("hello")) }),
		Sync(func(ctx Context) { ctx.SetVar("_", (true)) }),
	))
}
`,
		},
		{
			name: "slice literal",
			input: `package main

func test() {
	var x int = 10
	var y int = 20
	_ = []int{1, 2, 3}
	_ = []string{"hello", "world"}
	_ = []bool{true, false}
	_ = []int{x, y, 42}
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("y", (20)) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ([]int{1, 2, 3})) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ([]string{"hello", "world"})) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ([]bool{true, false})) }),
		Sync(func(ctx Context) { ctx.SetVar("_", ([]int{ctx.GetVar("x").(int), ctx.GetVar("y").(int), 42})) }),
	))
}
`,
		},
		{
			name: "function calls",
			input: `package main

func test() {
	var data []byte
	httpListen("GET", "http://example.com", nil, data)
	httpRequest("POST", "http://api.com", nil, nil)
	httpRequest("PUT", "http://api.com", nil, data)
	sleep("5s")
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		HttpListen(func(ctx Context) string { return "GET" }, func(ctx Context) string { return "http://example.com" }, func(ctx Context) map[string]string { return nil }, func(ctx Context) []byte { return ctx.GetVar("data").([]byte) }),
		HttpRequest(func(ctx Context) string { return "POST" }, func(ctx Context) string { return "http://api.com" }, func(ctx Context) map[string]string { return nil }, func(ctx Context) []byte { return nil }),
		HttpRequest(func(ctx Context) string { return "PUT" }, func(ctx Context) string { return "http://api.com" }, func(ctx Context) map[string]string { return nil }, func(ctx Context) []byte { return ctx.GetVar("data").([]byte) }),
		Sleep(func(ctx Context) string { return "5s" }),
	))
}
`,
		},
		{
			name: "if statement without else",
			input: `package main

func test() {
	var x int = 10
	var flag bool = true
	if flag {
		x = 20
	}
	_ = x
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("flag", (true)) }),
		If(func(ctx Context) bool { return ctx.GetVar("flag").(bool) }, Body(
			Sync(func(ctx Context) { ctx.SetVar("x", (20)) }),
		), Body(Pass())),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "if statement with else",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("flag", (true)) }),
		If(func(ctx Context) bool { return ctx.GetVar("flag").(bool) }, Body(
			Sync(func(ctx Context) { ctx.SetVar("x", (20)) }),
		), Body(
			Sync(func(ctx Context) { ctx.SetVar("x", (30)) }),
		)),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "if statement with else if",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("a", (true)) }),
		Sync(func(ctx Context) { ctx.SetVar("b", (false)) }),
		If(func(ctx Context) bool { return ctx.GetVar("a").(bool) }, Body(
			Sync(func(ctx Context) { ctx.SetVar("x", (20)) }),
		), Body(
			If(func(ctx Context) bool { return ctx.GetVar("b").(bool) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (30)) }),
			), Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "nested if statement",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("a", (true)) }),
		Sync(func(ctx Context) { ctx.SetVar("b", (false)) }),
		If(func(ctx Context) bool { return ctx.GetVar("a").(bool) }, Body(
			If(func(ctx Context) bool { return ctx.GetVar("b").(bool) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (20)) }),
			), Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (30)) }),
			)),
		), Body(Pass())),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "switch statement",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		If(func(ctx Context) bool { return ((ctx.GetVar("x").(int)) == (1)) }, Body(
			Sync(func(ctx Context) { ctx.SetVar("x", (20)) }),
		), Body(
			If(func(ctx Context) bool { return ((ctx.GetVar("x").(int)) == (2)) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (30)) }),
			), Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (40)) }),
			)),
		)),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "nested switch statement",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (10)) }),
		Sync(func(ctx Context) { ctx.SetVar("y", (20)) }),
		If(func(ctx Context) bool { return ((ctx.GetVar("x").(int)) == (1)) }, Body(
			If(func(ctx Context) bool { return ((ctx.GetVar("y").(int)) == (10)) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (100)) }),
			), Body(
				If(func(ctx Context) bool { return ((ctx.GetVar("y").(int)) == (20)) }, Body(
					Sync(func(ctx Context) { ctx.SetVar("x", (200)) }),
				), Body(Pass())),
			)),
		), Body(
			If(func(ctx Context) bool { return ((ctx.GetVar("x").(int)) == (2)) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (30)) }),
			), Body(Pass())),
		)),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "for loop with condition",
			input: `package main

func test() {
	var x int = 0
	for x < 3 {
		x = x + 1
	}
	_ = x
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("x", (0)) }),
		BodyLabeled("__label_13__",
			If(func(ctx Context) bool { return ((ctx.GetVar("x").(int)) < (3)) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("x", (((ctx.GetVar("x").(int)) + (1)))) }),
				Goto("__label_13__"),
			), Body(Pass())),
		),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("x").(int))) }),
	))
}
`,
		},
		{
			name: "for range with single variable",
			input: `package main

func test() {
	var nums []int = []int{1, 2, 3}
	var sum int = 0
	for i := range nums {
		sum = sum + i
	}
	_ = sum
}
`,
			want: `package main
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("nums", ([]int{1, 2, 3})) }),
		Sync(func(ctx Context) { ctx.SetVar("sum", (0)) }),
		BodyLabeled("__label_29__",
			Sync(func(ctx Context) { ctx.SetVar("i", (0)) }),
			If(func(ctx Context) bool { return (ctx.GetVar("i").(int) < len(ctx.GetVar("nums").([]int))) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("sum", (((ctx.GetVar("sum").(int)) + (ctx.GetVar("i").(int))))) }),
				Sync(func(ctx Context) { ctx.SetVar("i", ((ctx.GetVar("i").(int) + 1))) }),
				Goto("__label_29__"),
			), Body(Pass())),
		),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("sum").(int))) }),
	))
}
`,
		},
		{
			name: "for range with two variables",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("nums", ([]int{10, 20, 30})) }),
		Sync(func(ctx Context) { ctx.SetVar("sum", (0)) }),
		BodyLabeled("__label_29__",
			Sync(func(ctx Context) { ctx.SetVar("i", (0)) }),
			If(func(ctx Context) bool { return (ctx.GetVar("i").(int) < len(ctx.GetVar("nums").([]int))) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("v", (ctx.GetVar("nums").([]int)[ctx.GetVar("i").(int)])) }),
				Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("i").(int))) }),
				Sync(func(ctx Context) { ctx.SetVar("sum", (((ctx.GetVar("sum").(int)) + (ctx.GetVar("v").(int))))) }),
				Sync(func(ctx Context) { ctx.SetVar("i", ((ctx.GetVar("i").(int) + 1))) }),
				Goto("__label_29__"),
			), Body(Pass())),
		),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("sum").(int))) }),
	))
}
`,
		},
		{
			name: "nested for range loops",
			input: `package main

func test() {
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
func test() ProgramBlock {
	return Program(Body(
		Sync(func(ctx Context) { ctx.SetVar("grid", ([][]int{[]int{1, 2}, []int{3, 4}})) }),
		Sync(func(ctx Context) { ctx.SetVar("sum", (0)) }),
		BodyLabeled("__label_45__",
			Sync(func(ctx Context) { ctx.SetVar("i", (0)) }),
			If(func(ctx Context) bool { return (ctx.GetVar("i").(int) < len(ctx.GetVar("grid").([][]int))) }, Body(
				Sync(func(ctx Context) { ctx.SetVar("row", (ctx.GetVar("grid").([][]int)[ctx.GetVar("i").(int)])) }),
				BodyLabeled("__label_53__",
					Sync(func(ctx Context) { ctx.SetVar("j", (0)) }),
					If(func(ctx Context) bool { return (ctx.GetVar("j").(int) < len(ctx.GetVar("row").([]int))) }, Body(
						Sync(func(ctx Context) { ctx.SetVar("val", (ctx.GetVar("row").([]int)[ctx.GetVar("j").(int)])) }),
						Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("i").(int))) }),
						Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("j").(int))) }),
						Sync(func(ctx Context) { ctx.SetVar("sum", (((ctx.GetVar("sum").(int)) + (ctx.GetVar("val").(int))))) }),
						Sync(func(ctx Context) { ctx.SetVar("j", ((ctx.GetVar("j").(int) + 1))) }),
						Goto("__label_53__"),
					), Body(Pass())),
				),
				Sync(func(ctx Context) { ctx.SetVar("i", ((ctx.GetVar("i").(int) + 1))) }),
				Goto("__label_45__"),
			), Body(Pass())),
		),
		Sync(func(ctx Context) { ctx.SetVar("_", (ctx.GetVar("sum").(int))) }),
	))
}
`,
		},
	}

	runTranspilerTests(t, tests)
}

type TranspileTestCase struct {
	name  string
	input string
	want  string
}

func validateGoSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.go")
	if err != nil {
		t.Fatalf("Failed to create temp file for %s: %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = tempFile.WriteString(code)
	if err != nil {
		t.Fatalf("Failed to write to temp file for %s: %v", testName, err)
	}

	fmtCmd := exec.Command("go", "fmt", tempFile.Name())
	fmtOutput, fmtErr := fmtCmd.CombinedOutput()
	if fmtErr != nil {
		t.Errorf("Go fmt failed for %s:\n%s", testName, string(fmtOutput))
	}

	compCmd := exec.Command("go", "build", "-o", filepath.Join(os.TempDir(), "dummy"), tempFile.Name())
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf("Go compilation failed for %s:\n%s", testName, string(compOutput))
	}
}

func runTranspilerTests(t *testing.T, tests []TranspileTestCase) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validateGoSyntax(t, addStub(tt.input, stubInput), tt.name+" input")
			validateGoSyntax(t, addStub(tt.want, stubOutput), tt.name+" want")

			got_ast, err := Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			got, err := Transpile(*got_ast)
			if err != nil {
				t.Fatalf("transpile() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("Got %v, want %v", got, tt.want)
			}
		})
	}
}

func addStub(code string, stub string) string {
	if strings.Contains(code, "import (") {
		return strings.Replace(code, ")\n", ")"+stub, 1)
	} else {
		return strings.Replace(code, "package main", "package main"+stub, 1)
	}
}

const stubInput = `
func httpListen(method string, url string, headers map[string]string, data []byte) {}
func httpRequest(method string, url string, headers map[string]string, data []byte) {}
func sleep(duration string) {}

func main() {}

`

const stubOutput = `
type Context struct{}
func (c Context) SetVar(name string, value interface{}) {}
func (c Context) GetVar(name string) interface{} { return nil }
func (c Context) CreateChannel(args ...interface{}) string { return "" }

type Event interface{ eventID() string }

type TaskStatus interface{ isTaskStatus() }
type TaskPending struct{}
type TaskError struct{ err error }
type TaskDone struct{}
func (TaskPending) isTaskStatus() {}
func (TaskDone) isTaskStatus()    {}
func (TaskError) isTaskStatus()   {}

type StartFunc = func(ctx Context) ([]Event, error)
type TriggerFunc = func(ctx Context, event Event) TaskStatus

type Task struct {
	start   StartFunc
	trigger TriggerFunc
}

type Block interface{ isBlock() }

type BodyBlock struct{ stmts []Block }
type BodyLabeledBlock struct {
	label string
	stmts []Block
}

type AwaitBlock struct{ task Task }
type SyncBlock struct{ stmt func(Context) }
type RetBlock struct{ stmt func(Context) }
type IfBlock struct {
	expr func(Context) bool
	yes  Block
	no   Block
}
type PassBlock struct{}
type GotoBlock struct{ name string }
type ProgramBlock struct{ body Block }

func (BodyBlock) isBlock()        {}
func (BodyLabeledBlock) isBlock() {}
func (AwaitBlock) isBlock()       {}
func (SyncBlock) isBlock()        {}
func (RetBlock) isBlock()         {}
func (IfBlock) isBlock()          {}
func (PassBlock) isBlock()        {}
func (GotoBlock) isBlock()        {}
func (ProgramBlock) isBlock()     {}

func Body(stmts ...Block) BodyBlock {
	return BodyBlock{stmts: stmts}
}
func BodyLabeled(label string, stmts ...Block) BodyLabeledBlock {
	return BodyLabeledBlock{label: label, stmts: stmts}
}
func Await(start StartFunc, trigger TriggerFunc) AwaitBlock {
	return AwaitBlock{task: Task{start: start, trigger: trigger}}
}
func Sync(stmt func(Context)) SyncBlock {
	return SyncBlock{stmt: stmt}
}
func Ret(stmt func(Context)) RetBlock {
	return RetBlock{stmt: stmt}
}
func If(expr func(Context) bool, yes Block, no Block) IfBlock {
	return IfBlock{expr: expr, yes: yes, no: no}
}
func Pass() PassBlock {
	return PassBlock{}
}
func Goto(name string) GotoBlock {
	return GotoBlock{name: name}
}
func Program(body Block) ProgramBlock {
	return ProgramBlock{body: body}
}

func HttpListen(method func(Context) string, url func(Context) string, headers func(Context) map[string]string, data func(Context) []byte) AwaitBlock {
	return Await(func(ctx Context) ([]Event, error) { return []Event{}, nil }, func(ctx Context, event Event) TaskStatus { return TaskDone{} })
}
func HttpRequest(method func(Context) string, url func(Context) string, headers func(Context) map[string]string, data func(Context) []byte) SyncBlock {
	return Sync(func(ctx Context) {})
}
func Sleep(duration func(Context) string) AwaitBlock {
	return Await(func(ctx Context) ([]Event, error) { return []Event{}, nil }, func(ctx Context, event Event) TaskStatus { return TaskDone{} })
}

func main() {}

`
