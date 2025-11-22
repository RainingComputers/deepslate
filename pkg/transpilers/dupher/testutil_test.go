package dupher_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
)

type parseTestCase struct {
	name        string
	input       string
	want        any
	wantErr     bool
	wantErrMsg  string
	wantErrLine int
	wantErrCol  int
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
	parseTestCase | transpileTestCase | transpileErrorTestCase
}

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(any(tt).(interface{ getName() string }).getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

func (t parseTestCase) getName() string          { return t.name }
func (t transpileTestCase) getName() string      { return t.name }
func (t transpileErrorTestCase) getName() string { return t.name }

func runParserTest(
	t *testing.T,
	tt parseTestCase,
	wrap func(string) string,
	unwrap func(*dupher.ProgramNode) any,
) {
	input := tt.input
	if wrap != nil {
		input = wrap(tt.input)
	}

	tokens := dupher.Tokenize(input)
	got, err := dupher.Parse(tokens, input)

	if tt.wantErr || tt.wantErrMsg != "" {
		if err == nil {
			t.Errorf("expected error but got nil")
			return
		}

		parseErr, ok := err.(*transpilers.ParseError)
		if !ok {
			t.Errorf("expected ParseError, got %T", err)
			return
		}

		if tt.wantErrMsg != "" &&
			!strings.Contains(parseErr.Message, tt.wantErrMsg) {
			t.Errorf(
				"expected error message to contain %q, got %q",
				tt.wantErrMsg,
				parseErr.Message,
			)
			return
		}

		if tt.wantErrLine != 0 && parseErr.Line != tt.wantErrLine {
			t.Errorf("expected error line %d, got %d", tt.wantErrLine, parseErr.Line)
			return
		}

		if tt.wantErrCol != 0 && parseErr.Column != tt.wantErrCol {
			t.Errorf("expected error column %d, got %d", tt.wantErrCol, parseErr.Column)
			return
		}

		return
	}

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tt.want == nil {
		// No want specified, just checking for successful parse
		return
	}

	var actual any = got
	if unwrap != nil {
		actual = unwrap(got)
	}

	if !deepEqual(actual, tt.want) {
		t.Errorf("got %v, want %v", actual, tt.want)
	}
}

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	tokens := dupher.Tokenize(tt.input)
	got_ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	got, err := dupher.Transpile(*got_ast)
	if err != nil {
		t.Fatalf("transpile error = %v", err)
	}

	if got != tt.want {
		t.Errorf("got %v, want %v", got, tt.want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	tokens := dupher.Tokenize(tt.input)
	ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	_, err = dupher.Transpile(*ast)
	if err == nil {
		t.Fatalf("expected transpile error but got none")
	}

	transpileErr, ok := err.(*transpilers.TranspileError)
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

func deepEqual(a, b any) bool {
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
	data, err := os.ReadFile("../../stdlib/stubs.go")
	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.Replace(content, "package stdlib", "", 1)

	return "\n" + content + "\nfunc main() {}\n\n"
}

func stubOutput() string {
	data, err := os.ReadFile("../../blocks.go")
	if err != nil {
		panic(err)
	}

	content := string(data)
	content = strings.Replace(content, "package deepslate", "", 1)

	return "\n" + content + "\nfunc main() {}\n\n"
}
