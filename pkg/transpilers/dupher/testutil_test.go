package dupher_test

import (
	"fmt"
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
	projectRoot := repoRoot()
	validateGoSyntax(t, tt.input, tt.name+" input", projectRoot)

	quotedInput := strconv.Quote(tt.input)
	want := strings.ReplaceAll(tt.want, "<input>", quotedInput)

	validateGoSyntax(t, want, tt.name+" want", projectRoot)

	tokens := dupher.Tokenize(tt.input)
	got_ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	got, err := dupher.Transpile(*got_ast, tt.input, transpileDir(projectRoot))
	if err != nil {
		t.Fatalf("transpile error %v", err)
	}

	if got != want {
		t.Errorf("transpile result mismatch got %q want %q", got, want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	projectRoot := repoRoot()
	tokens := dupher.Tokenize(tt.input)
	ast, err := dupher.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	_, err = dupher.Transpile(*ast, tt.input, transpileDir(projectRoot))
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

func validateGoSyntax(
	t *testing.T,
	code string,
	testName string,
	projectRoot string,
) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "dupher_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir for %s %v", testName, err)
	}
	defer os.RemoveAll(tmpDir)

	goMod := fmt.Sprintf(
		"module test\n\ngo 1.25.1\n\n"+
			"require (\n"+
			"\tgithub.com/RainingComputers/deepslate v0.0.0\n"+
			"\tgithub.com/RainingComputers/deepslate/prelude v0.0.0\n"+
			")\n\n"+
			"replace github.com/RainingComputers/deepslate => %s\n"+
			"replace github.com/RainingComputers/deepslate/prelude => %s\n",
		projectRoot,
		filepath.Join(projectRoot, "prelude"),
	)

	err = os.WriteFile(
		filepath.Join(tmpDir, "go.mod"),
		[]byte(goMod), 0644,
	)
	if err != nil {
		t.Fatalf("failed to write go.mod for %s %v", testName, err)
	}

	code += "\nfunc main() {}\n"

	mainPath := filepath.Join(tmpDir, "main.go")
	err = os.WriteFile(
		mainPath, []byte(code), 0644,
	)
	if err != nil {
		t.Fatalf("failed to write main.go for %s %v", testName, err)
	}

	fmtCmd := exec.Command("go", "fmt", mainPath)
	fmtCmd.Dir = tmpDir
	fmtOutput, fmtErr := fmtCmd.CombinedOutput()
	if fmtErr != nil {
		t.Errorf(
			"go fmt failed for %s:\n%s",
			testName, string(fmtOutput),
		)
	}

	compCmd := exec.Command(
		"go", "build", "-mod=mod", "-o",
		filepath.Join(os.TempDir(), "dummy"),
		".",
	)
	compCmd.Dir = tmpDir
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf(
			"go build failed for %s:\n%s",
			testName, string(compOutput),
		)
	}
}

func transpileDir(projectRoot string) string {
	return filepath.Join(projectRoot, "prelude")
}

func repoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	return filepath.Dir(filepath.Dir(filepath.Dir(wd)))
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
