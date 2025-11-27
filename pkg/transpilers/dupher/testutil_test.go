package dupher_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
)

type parseTestCase struct {
	name  string
	input string
	want  any
}

type parseErrorTestCase struct {
	name          string
	input         string
	expectedError string
	errorLine     int
	errorCol      int
}

type transpileTestCase struct {
	name  string
	input string
	want  string
}

type transpileErrorTestCase struct {
	name          string
	input         string
	expectedError string
}

type testCase interface {
	getName() string
}

func (tc parseTestCase) getName() string          { return tc.name }
func (tc parseErrorTestCase) getName() string     { return tc.name }
func (tc transpileTestCase) getName() string      { return tc.name }
func (tc transpileErrorTestCase) getName() string { return tc.name }

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(tt.getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

func runParserTest(
	t *testing.T,
	tt parseTestCase,
	wrap func(string) string,
	unwrap func(*dupher.ProgramNode) any,
) {
	input := tt.input
	if wrap != nil {
		input = wrap(input)
	}

	tokens := dupher.Tokenize(input)
	got, err := dupher.Parse(tokens, input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	var actual any
	if unwrap != nil {
		actual = unwrap(got)
	} else {
		actual = got
	}

	if tt.want != nil && !isEqualWant(actual, tt.want) {
		t.Errorf("parse result mismatch got %v want %v", actual, tt.want)
	}
}

func runParserErrorTest(t *testing.T, tt parseErrorTestCase) {
	tokens := dupher.Tokenize(tt.input)
	_, err := dupher.Parse(tokens, tt.input)
	if err == nil {
		t.Fatalf("expected parse error but got nil")
	}

	parseErr, ok := err.(*transpilers.ParseError)
	if !ok {
		t.Fatalf("expected parse error but got %T %v", err, err)
	}

	if !strings.Contains(parseErr.Message, tt.expectedError) {
		t.Errorf(
			"error message mismatch got %q want %q",
			parseErr.Message,
			tt.expectedError,
		)
	}

	if tt.errorLine != 0 && parseErr.Line != tt.errorLine {
		t.Errorf("error line mismatch got %d want %d", parseErr.Line, tt.errorLine)
	}

	if tt.errorCol != 0 && parseErr.Column != tt.errorCol {
		t.Errorf("error column mismatch got %d want %d", parseErr.Column, tt.errorCol)
	}
}

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	validateGoSyntax(t, addStub(tt.input, stubInput()), tt.name+" input")

	quotedInput := strconv.Quote(tt.input)
	want := strings.ReplaceAll(tt.want, "<input>", quotedInput)
	validateGoSyntax(t, addStub(want, stubOutput()), tt.name+" want")

	tokens := dupher.Tokenize(tt.input)
	got_ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	got, err := dupher.Transpile(*got_ast, tt.input)
	if err != nil {
		t.Fatalf("transpile error %v", err)
	}

	if got != want {
		t.Errorf("transpile result mismatch got %q want %q", got, want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	tokens := dupher.Tokenize(tt.input)
	ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	_, err = dupher.Transpile(*ast, tt.input)
	if err == nil {
		t.Fatalf("expected transpile error but got nil")
	}

	transpileErr, ok := err.(*transpilers.TranspileError)
	if !ok {
		t.Fatalf("expected transpile error but got %T %v", err, err)
	}

	if !strings.Contains(transpileErr.Message, tt.expectedError) {
		t.Errorf(
			"error message mismatch got %q want %q",
			transpileErr.Message,
			tt.expectedError,
		)
	}
}

func validateGoSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.go")
	if err != nil {
		t.Fatalf("failed to create temp file for %s %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = tempFile.WriteString(code)
	if err != nil {
		t.Fatalf("failed to write to temp file for %s %v", testName, err)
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
	data, err := os.ReadFile("../../../prelude/stubs.go")
	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.Replace(content, "package prelude", "", 1)

	return "\n" + content + "\nfunc main() {}\n\n"
}

func stubOutput() string {
	return "\nfunc main() {}\n"
}

func isEqualWant(a, b any) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case transpilers.Node:
		if bv, ok := b.(transpilers.Node); ok {
			return dupher.IsEqualNode(av, bv)
		}

	case []dupher.StmtNode:
		if bv, ok := b.([]dupher.StmtNode); ok {
			if len(av) != len(bv) {
				return false
			}

			for i := range av {
				if !dupher.IsEqualNode(av[i], bv[i]) {
					return false
				}
			}

			return true
		}
	}
	return false
}
