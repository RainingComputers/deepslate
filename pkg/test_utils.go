package dupher

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type ParseTestCase struct {
	name        string
	input       string
	want        any
	wantErr     bool
	wantErrMsg  string
	wantErrLine int
	wantErrCol  int
}

type TranspileTestCase struct {
	name  string
	input string
	want  string
}

type TranspileErrorTestCase struct {
	name          string
	input         string
	expectedError string
}

type CompilerTestCase struct {
	name       string
	prog       ProgramBlock
	wantInstrs []Instruction
}

type InterpreterTestCase struct {
	name  string
	prog  ProgramBlock
	steps []testStep
}

type testStep struct {
	notify     EventNotify
	wantDone   bool
	wantPC     int
	wantEvents int
	wantErr    bool
	wantErrMsg string
	wantVars   map[string]any
}

type testCase interface {
	getName() string
}

func (tc ParseTestCase) getName() string          { return tc.name }
func (tc TranspileTestCase) getName() string      { return tc.name }
func (tc TranspileErrorTestCase) getName() string { return tc.name }
func (tc CompilerTestCase) getName() string       { return tc.name }
func (tc InterpreterTestCase) getName() string    { return tc.name }

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(tt.getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

func runParserTest(
	t *testing.T,
	tt ParseTestCase,
	wrap func(string) string,
	unwrap func(*ProgramNode) any,
) {
	input := tt.input
	if wrap != nil {
		input = wrap(tt.input)
	}

	tokens := Tokenize(input)
	got, err := Parse(tokens, input)

	if tt.wantErr || tt.wantErrMsg != "" {
		if err == nil {
			t.Errorf("expected error but got nil")
			return
		}

		parseErr, ok := err.(*ParseError)
		if !ok {
			t.Errorf("expected ParseError, got %T", err)
			return
		}

		if tt.wantErrMsg != "" &&
			!strings.Contains(parseErr.Message, tt.wantErrMsg) {
			t.Errorf(
				"error message = %q, want containing %q",
				parseErr.Message,
				tt.wantErrMsg,
			)
		}

		if tt.wantErrLine != 0 && parseErr.Line != tt.wantErrLine {
			t.Errorf("error line = %d, want %d", parseErr.Line, tt.wantErrLine)
		}

		if tt.wantErrCol != 0 && parseErr.Column != tt.wantErrCol {
			t.Errorf("error column = %d, want %d", parseErr.Column, tt.wantErrCol)
		}

		return
	}

	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	var actual any
	if unwrap != nil {
		actual = unwrap(got)
	} else {
		actual = got
	}

	if tt.want != nil && !isEqualWant(actual, tt.want) {
		t.Errorf("got %v, want %v", actual, tt.want)
	}
}

func runTranspilerTest(t *testing.T, tt TranspileTestCase) {
	validateGoSyntax(t, addStub(tt.input, stubInput()), tt.name+" input")
	validateGoSyntax(t, addStub(tt.want, stubOutput()), tt.name+" want")

	tokens := Tokenize(tt.input)
	got_ast, err := Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	got, err := Transpile(*got_ast)
	if err != nil {
		t.Fatalf("transpile error = %v", err)
	}

	if got != tt.want {
		t.Errorf("got %v, want %v", got, tt.want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt TranspileErrorTestCase) {
	tokens := Tokenize(tt.input)
	ast, err := Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	_, err = Transpile(*ast)
	if err == nil {
		t.Fatalf("expected transpile error but got none")
	}

	transpileErr, ok := err.(*TranspileError)
	if !ok {
		t.Fatalf("expected TranspileError but got %T: %v", err, err)
	}

	if !strings.Contains(transpileErr.Message, tt.expectedError) {
		t.Errorf(
			"expected error message to contain %q, got %q",
			tt.expectedError,
			transpileErr.Message,
		)
	}
}

func runCompilerTest(t *testing.T, tt CompilerTestCase) {
	gotInstrs := Compile(tt.prog)

	if len(gotInstrs) != len(tt.wantInstrs) {
		t.Errorf(
			"got %d instructions, want %d",
			len(gotInstrs),
			len(tt.wantInstrs),
		)
	}

	for i := range gotInstrs {
		if i >= len(tt.wantInstrs) {
			break
		}
		gotType := getInstrType(gotInstrs[i])
		wantType := getInstrType(tt.wantInstrs[i])
		if gotType != wantType {
			t.Errorf(
				"instruction %d type mismatch: got %s, want %s",
				i,
				gotType,
				wantType,
			)
		}

		if jumpInstr, ok := gotInstrs[i].(Jump); ok {
			wantJump := tt.wantInstrs[i].(Jump)
			if jumpInstr.Loc != wantJump.Loc {
				t.Errorf(
					"instruction %d jump location mismatch: got %d, want %d",
					i,
					jumpInstr.Loc,
					wantJump.Loc,
				)
			}
		}

		if branchInstr, ok := gotInstrs[i].(Branch); ok {
			wantBranch := tt.wantInstrs[i].(Branch)
			if branchInstr.No != wantBranch.No {
				t.Errorf(
					"instruction %d branch no mismatch: got %d, want %d",
					i,
					branchInstr.No,
					wantBranch.No,
				)
			}
		}
	}
}

func runInterpreterTest(t *testing.T, tt InterpreterTestCase) {
	ctx := &testContext{}
	instr := Compile(tt.prog)
	iso := NewIsolate(ctx, instr, 0, 0)

	for i, step := range tt.steps {
		done, events, err := iso.Run(step.notify)

		if step.wantErr {
			if err == nil {
				t.Fatalf("step %d: expected error, got nil", i)
			}
			if step.wantErrMsg != "" && err.Error() != step.wantErrMsg {
				t.Errorf(
					"step %d: error mismatch: got %q, want %q",
					i,
					err.Error(),
					step.wantErrMsg,
				)
			}
			return
		}

		if err != nil {
			t.Fatalf("step %d: unexpected error: %v", i, err)
		}

		if done != step.wantDone {
			t.Errorf(
				"step %d: done mismatch: got %v, want %v",
				i,
				done,
				step.wantDone,
			)
		}

		if iso.pc != step.wantPC {
			t.Errorf(
				"step %d: pc mismatch: got %d, want %d",
				i,
				iso.pc,
				step.wantPC,
			)
		}

		if len(events) != step.wantEvents {
			t.Errorf(
				"step %d: events count mismatch: got %d, want %d",
				i,
				len(events),
				step.wantEvents,
			)
		}

		if step.wantVars != nil {
			for key, want := range step.wantVars {
				got := ctx.GetVar(key)
				if got != want {
					t.Errorf(
						"step %d: var %s mismatch: got %v, want %v",
						i,
						key,
						got,
						want,
					)
				}
			}
		}
	}
}

func validateGoSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.go")
	if err != nil {
		t.Fatalf("failed to create temp file for %s: %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = tempFile.WriteString(code)
	if err != nil {
		t.Fatalf("failed to write to temp file for %s: %v", testName, err)
	}

	fmtCmd := exec.Command("go", "fmt", tempFile.Name())
	fmtOutput, fmtErr := fmtCmd.CombinedOutput()
	if fmtErr != nil {
		t.Errorf("go fmt failed for %s:\n%s", testName, string(fmtOutput))
	}

	compCmd := exec.Command(
		"go",
		"build",
		"-o",
		filepath.Join(os.TempDir(), "dummy"),
		tempFile.Name(),
	)
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf("go compilation failed for %s:\n%s", testName, string(compOutput))
	}
}

func addStub(code string, stub string) string {
	if strings.Contains(code, "import (") {
		return strings.Replace(code, ")\n", ")"+stub, 1)
	} else {
		return strings.Replace(code, "package main", "package main"+stub, 1)
	}
}

func stubInput() string {
	data, err := os.ReadFile("stdlib/stubs.go")
	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.Replace(content, "package stdlib", "", 1)

	return "\n" + content + "\nfunc main() {}\n\n"
}

func stubOutput() string {
	data, err := os.ReadFile("blocks.go")
	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.Replace(content, "package dupher", "", 1)

	return "\n" + content + "\nfunc main() {}\n\n"
}

func getInstrType(instr Instruction) string {
	switch instr.(type) {
	case Step:
		return "Step"
	case Branch:
		return "Branch"
	case Select:
		return "Select"
	case Exit:
		return "Exit"
	case Jump:
		return "Jump"
	case Nop:
		return "Nop"
	default:
		return "Unknown"
	}
}

func isEqualWant(a, b any) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case Node:
		if bv, ok := b.(Node); ok {
			return IsEqualNode(av, bv)
		}

	case []StmtNode:
		if bv, ok := b.([]StmtNode); ok {
			if len(av) != len(bv) {
				return false
			}

			for i := range av {
				if !IsEqualNode(av[i], bv[i]) {
					return false
				}
			}

			return true
		}
	}
	return false
}

type testContext struct {
	vars map[string]any
}

func (c *testContext) SetVar(name string, value any) {
	if c.vars == nil {
		c.vars = make(map[string]any)
	}
	c.vars[name] = value
}

func (c *testContext) GetVar(name string) any {
	return c.vars[name]
}

func (c *testContext) CreateChannel(args ...any) string {
	return ""
}
