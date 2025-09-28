package dupher

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const ctxStub = `
type ctxType struct{}
func (c ctxType) SetVar(name string, value interface{}) {}
func (c ctxType) GetVar(name string) interface{} { return nil }
func (c ctxType) CreateChannel(args ...interface{}) string { return "" }

var ctx ctxType

`

type TranspileTestCase struct {
	name  string
	input string
	want  string
}

func addStub(code string) string {
	if strings.Contains(code, "import (") {
		return strings.Replace(code, ")\n", ")"+ctxStub, 1)
	} else {
		return strings.Replace(code, "package main", "package main"+ctxStub, 1)
	}
}

func validateGoSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.go")
	if err != nil {
		t.Fatalf("Failed to create temp file for %s: %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := tempFile.WriteString(code); err != nil {
		t.Fatalf("Failed to write to temp file for %s: %v", testName, err)
	}
	tempFile.Close()

	cmd := exec.Command("go", "build", "-o", filepath.Join(os.TempDir(), "dummy"), tempFile.Name())
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	if err != nil {
		t.Errorf("Go compilation failed for %s:\n%s", testName, outputStr)
	}
}

func runTranspilerTests(t *testing.T, tests []TranspileTestCase) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validateGoSyntax(t, tt.input, tt.name+" input")
			validateGoSyntax(t, addStub(tt.want), tt.name+" want")

			p := NewParser(tt.input)
			got_ast, err := p.Parse()

			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			got, err := transpile(*got_ast)
			if err != nil {
				t.Fatalf("transpile() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("Got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTranspiler(t *testing.T) {
	tests := []TranspileTestCase{
		{
			name: "program skeleton",
			input: `package main

func main() {
}
`,
			want: `package main
func main() {
}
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

func main() {}
`,
			want: `package main
func test() int {
	ctx.SetVar("x", (42))
	ctx.SetVar("y", (10))
	ctx.SetVar("x", (5))
	ctx.SetVar("_", (ctx.GetVar("x").(int)))
	return (ctx.GetVar("y").(int))
}
func main() {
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

func main() {}
`,
			want: `package main
func test() {
	ctx.SetVar("x", (1))
	ctx.SetVar("y", (2))
	ctx.SetVar("a", (3))
	ctx.SetVar("b", (4))
	ctx.SetVar("n", (5))
	ctx.SetVar("flag", (false))
	ctx.SetVar("_", (((ctx.GetVar("x").(int)) + (ctx.GetVar("y").(int)))))
	ctx.SetVar("_", (((ctx.GetVar("a").(int)) * (ctx.GetVar("b").(int)))))
	ctx.SetVar("_", ((!(ctx.GetVar("flag").(bool)))))
	ctx.SetVar("_", (ctx.GetVar("n").(int)))
	ctx.SetVar("_", (42))
	ctx.SetVar("_", ("hello"))
	ctx.SetVar("_", (true))
}
func main() {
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

func main() {}
`,
			want: `package main
func test() {
	ctx.SetVar("x", (10))
	ctx.SetVar("y", (20))
	ctx.SetVar("_", ([]int{1, 2, 3}))
	ctx.SetVar("_", ([]string{"hello", "world"}))
	ctx.SetVar("_", ([]bool{true, false}))
	ctx.SetVar("_", ([]int{ctx.GetVar("x").(int), ctx.GetVar("y").(int), 42}))
}
func main() {
}
`,
		},
		{
			name: "channel expression",
			input: `package main

func test() {
	var size int = 10
	_ = make(chan int)
	_ = make(chan string, 5)
	_ = make(chan bool, size)
}

func main() {}
`,
			want: `package main
func test() {
	ctx.SetVar("size", (10))
	ctx.SetVar("_", (ctx.CreateChannel()))
	ctx.SetVar("_", (ctx.CreateChannel(5)))
	ctx.SetVar("_", (ctx.CreateChannel(ctx.GetVar("size").(int))))
}
func main() {
}
`,
		},
	}

	runTranspilerTests(t, tests)
}
