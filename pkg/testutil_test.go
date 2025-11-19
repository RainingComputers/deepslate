package dupher_test

import (
	"context"
	"encoding/gob"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"

	"github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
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

type compilerTestCase struct {
	name       string
	prog       dupher.ProgramBlock
	wantInstrs []dupher.Instruction
}

type isolateTestCase struct {
	name  string
	prog  dupher.ProgramBlock
	steps []testStep
}

type testStep struct {
	notify     platforms.EventNotify
	wantDone   bool
	wantPC     int
	wantEvents int
	wantErr    bool
	wantErrMsg string
	wantVars   map[string]any
}

type workerTestCase struct {
	name       string
	source     string
	steps      []workerTestStep
	wantTraces []platforms.Trace
}

func (tc workerTestCase) getName() string {
	return tc.name
}

type workerTestStep struct {
	request  *httpRequest
	sleep    time.Duration
	wantVars map[string]any
}

type httpRequest struct {
	method string
	path   string
	body   string
}

type testCase interface {
	getName() string
}

func (tc parseTestCase) getName() string          { return tc.name }
func (tc transpileTestCase) getName() string      { return tc.name }
func (tc transpileErrorTestCase) getName() string { return tc.name }
func (tc compilerTestCase) getName() string       { return tc.name }
func (tc isolateTestCase) getName() string        { return tc.name }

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
		input = wrap(tt.input)
	}

	tokens := dupher.Tokenize(input)
	got, err := dupher.Parse(tokens, input)

	if tt.wantErr || tt.wantErrMsg != "" {
		if err == nil {
			t.Errorf("expected error but got nil")
			return
		}

		parseErr, ok := err.(*dupher.ParseError)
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

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	validateGoSyntax(t, addStub(tt.input, stubInput()), tt.name+" input")
	validateGoSyntax(t, addStub(tt.want, stubOutput()), tt.name+" want")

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

	transpileErr, ok := err.(*dupher.TranspileError)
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

func runCompilerTest(t *testing.T, tt compilerTestCase) {
	gotInstrs := dupher.Compile(tt.prog)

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

		if jumpInstr, ok := gotInstrs[i].(dupher.Jump); ok {
			wantJump := tt.wantInstrs[i].(dupher.Jump)
			if jumpInstr.Loc != wantJump.Loc {
				t.Errorf(
					"instruction %d jump location mismatch: got %d, want %d",
					i,
					jumpInstr.Loc,
					wantJump.Loc,
				)
			}
		}

		if branchInstr, ok := gotInstrs[i].(dupher.Branch); ok {
			wantBranch := tt.wantInstrs[i].(dupher.Branch)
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

func runIsolateTest(t *testing.T, tt isolateTestCase) {
	ctx := NewTestContext()
	instr := dupher.Compile(tt.prog)
	iso := dupher.NewIsolate(ctx, instr, 0, 0)

	for i, step := range tt.steps {
		done, events, err := iso.RunStep(step.notify)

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

		if iso.Pc() != step.wantPC {
			t.Errorf(
				"step %d: pc mismatch: got %d, want %d",
				i,
				iso.Pc(),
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

func runWorkerTest(
	t *testing.T,
	tc workerTestCase,
	isolateName string,
	flowName string,
	httpAddr string,
	controlAddr string,
) {
	createIsolate(t, controlAddr, isolateName, flowName)

	for stepIdx, step := range tc.steps {
		if step.request != nil {
			url := fmt.Sprintf("http://%s%s", httpAddr, step.request.path)
			resp, err := http.Post(
				url,
				"application/json",
				strings.NewReader(step.request.body),
			)
			if err != nil {
				t.Fatalf("step %d: failed to send request: %v", stepIdx, err)
			}
			resp.Body.Close()
			time.Sleep(200 * time.Millisecond)
		}

		if step.sleep != 0 {
			time.Sleep(step.sleep)
		}

		if step.wantVars != nil {
			for varName, wantValue := range step.wantVars {
				gotValue, err := getVar(controlAddr, isolateName, varName)
				if err != nil {
					t.Errorf("step %d: failed to get var %s: %v", stepIdx, varName, err)
					continue
				}

				if gotValue != wantValue {
					t.Errorf(
						"step %d: var %s mismatch: got %v, want %v",
						stepIdx,
						varName,
						gotValue,
						wantValue,
					)
				}
			}
		}
	}

	if tc.wantTraces != nil {
		gotTraces, err := getTrace(controlAddr, isolateName)
		if err != nil {
			t.Errorf("failed to get traces: %v", err)
			return
		}

		if len(gotTraces) != len(tc.wantTraces) {
			t.Errorf(
				"trace count mismatch: got %d, want %d",
				len(gotTraces),
				len(tc.wantTraces),
			)
			return
		}

		for i, wantTrace := range tc.wantTraces {
			gotTrace := gotTraces[i]
			if gotTrace.Key != wantTrace.Key ||
				gotTrace.PC != wantTrace.PC ||
				gotTrace.Terminated != wantTrace.Terminated {
				t.Errorf(
					"trace %d mismatch:\ngot:  %+v\nwant: %+v",
					i,
					gotTrace,
					wantTrace,
				)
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

func getInstrType(instr dupher.Instruction) string {
	switch instr.(type) {
	case dupher.Step:
		return "Step"
	case dupher.Branch:
		return "Branch"
	case dupher.Select:
		return "Select"
	case dupher.Exit:
		return "Exit"
	case dupher.Jump:
		return "Jump"
	case dupher.Nop:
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
	case dupher.Node:
		if bv, ok := b.(dupher.Node); ok {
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

func spawnBinary(
	tests []workerTestCase,
) (map[string]string, string, string, func(), error) {
	ctx := context.Background()

	pg, dburl, err := startPostgres(ctx)
	if err != nil {
		return nil, "", "", nil, fmt.Errorf("failed to start postgres container: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "dupher-worker-test-*")
	if err != nil {
		testcontainers.TerminateContainer(pg)
		return nil, "", "", nil, err
	}

	path, nameMap, err := buildBinary(tests, tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		testcontainers.TerminateContainer(pg)
		return nil, "", "", nil, err
	}

	httpAddr := "localhost:18765"
	controlAddr := "localhost:18766"

	cmd := exec.Command(path, dburl, httpAddr, "2")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Start()
	if err != nil {
		os.RemoveAll(tmpDir)
		testcontainers.TerminateContainer(pg)
		return nil, "", "", nil, err
	}

	time.Sleep(2000 * time.Millisecond)

	cleanup := func() {
		cmd.Process.Signal(syscall.SIGINT)
		cmd.Wait()
		os.RemoveAll(tmpDir)
		testcontainers.TerminateContainer(pg)
	}

	return nameMap, httpAddr, controlAddr, cleanup, nil
}

func startPostgres(ctx context.Context) (*postgres.PostgresContainer, string, error) {
	pg, err := postgres.Run(ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, "", err
	}

	dburl, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, "", err
	}

	return pg, dburl, nil
}

func buildBinary(
	testCases []workerTestCase,
	tmpDir string,
) (string, map[string]string, error) {
	var funcCodes []string
	var flowNames []string
	nameMap := make(map[string]string)

	for _, tc := range testCases {
		funcCode, flowName, err := transpileFlow(tc.source)
		if err != nil {
			return "", nil, err
		}

		funcCodes = append(funcCodes, funcCode)
		flowNames = append(flowNames, flowName)
		nameMap[tc.name] = flowName
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", nil, fmt.Errorf("get working dir: %w", err)
	}
	root := filepath.Dir(wd)

	mainGoMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", nil, fmt.Errorf("read main go.mod: %w", err)
	}

	goMod := goModSource(string(mainGoMod), root)

	err = os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644)
	if err != nil {
		return "", nil, fmt.Errorf("write go.mod: %w", err)
	}

	mainGoSum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err == nil {
		err = os.WriteFile(filepath.Join(tmpDir, "go.sum"), mainGoSum, 0644)
		if err != nil {
			return "", nil, fmt.Errorf("write go.sum: %w", err)
		}
	}

	binWrapper := binSource(funcCodes, flowNames)

	mainFile := filepath.Join(tmpDir, "main.go")
	err = os.WriteFile(mainFile, []byte(binWrapper), 0644)
	if err != nil {
		return "", nil, fmt.Errorf("write main.go: %w", err)
	}

	path := filepath.Join(tmpDir, "worker")
	cmd := exec.Command("go", "build", "-o", path, mainFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", nil, fmt.Errorf("build binary: %w\noutput: %s", err, string(output))
	}

	return path, nameMap, nil
}

func transpileFlow(source string) (string, string, error) {
	tokens := dupher.Tokenize(source)

	ast, err := dupher.Parse(tokens, source)
	if err != nil {
		return "", "", fmt.Errorf("parse error: %w", err)
	}
	if len(ast.Decls) == 0 {
		return "", "", fmt.Errorf("no function declaration found")
	}
	if len(ast.Decls) > 1 {
		return "", "", fmt.Errorf(
			"only one function declaration is allowed, found %d",
			len(ast.Decls),
		)
	}

	transpiled, err := dupher.Transpile(*ast)
	if err != nil {
		return "", "", fmt.Errorf("transpile error: %w", err)
	}

	funcDecl, ok := ast.Decls[0].(*dupher.FuncDeclNode)
	if !ok {
		return "", "", fmt.Errorf("expected function declaration")
	}

	flowName := funcDecl.Name
	if flowName == "" || !unicode.IsUpper(rune(flowName[0])) {
		return "", "", fmt.Errorf(
			"function name %q must start with a capital letter to be exported",
			flowName,
		)
	}

	funcCode, err := stripImpDecl(transpiled)
	if err != nil {
		return "", "", err
	}

	return funcCode, flowName, nil
}

func stripImpDecl(transpiled string) (string, error) {
	funcStart := strings.Index(transpiled, "func ")
	if funcStart == -1 {
		return "", fmt.Errorf("could not find function in transpiled code")
	}

	return transpiled[funcStart:], nil
}

func goModSource(mainGoMod string, dupherRoot string) string {
	goMod := strings.Replace(
		mainGoMod,
		"module github.com/RainingComputers/dupher",
		"module workerbin",
		1,
	)
	goMod += fmt.Sprintf(
		"\nreplace github.com/RainingComputers/dupher => %s\n",
		dupherRoot,
	)
	goMod += "require github.com/RainingComputers/dupher v0.0.0\n"

	return goMod
}

func binSource(funcCodes []string, flowNames []string) string {
	var funcs strings.Builder
	for _, funcCode := range funcCodes {
		funcs.WriteString(funcCode)
		funcs.WriteString("\n\n")
	}

	var progBlocks strings.Builder
	for i, flowName := range flowNames {
		if i > 0 {
			progBlocks.WriteString("\n\t")
		}
		progBlocks.WriteString(
			fmt.Sprintf(
				"programBlocks[\"%s\"] = %s()",
				flowName,
				flowName,
			),
		)
	}

	var progMap strings.Builder
	for i, flowName := range flowNames {
		if i > 0 {
			progMap.WriteString("\n\t")
		}
		progMap.WriteString(
			fmt.Sprintf(
				"programs[\"%s\"] = du.Compile(programBlocks[\"%s\"])",
				flowName,
				flowName,
			),
		)
	}

	return fmt.Sprintf(
		`
package main

import (
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	du "github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms"
	"github.com/RainingComputers/dupher/pkg/platforms/postgres"
)

%s

func run() error {
	if len(os.Args) != 4 {
		return fmt.Errorf(
			"Usage: %%s <dburl> <httpaddr> <parallelism>",
			os.Args[0],
		)
	}

	dburl := os.Args[1]
	httpAddr := os.Args[2]
	parallelism, err := strconv.Atoi(os.Args[3])
	if err != nil {
		return fmt.Errorf("invalid parallelism: %%w", err)
	}

	platform, err := postgres.NewPostgres(
		dburl,
		httpAddr,
		100,
		5,
		100,
	)
	if err != nil {
		return fmt.Errorf("failed to create platform: %%w", err)
	}

	programBlocks := make(map[string]du.ProgramBlock)
	%s

	programs := make(map[string][]du.Instruction)
	%s

	create, get, trace, shutdown, err := du.SpawnWorkers(
		uint(parallelism),
		platform,
		programs,
	)
	if err != nil {
		return fmt.Errorf("failed to spawn workers: %%w", err)
	}
	defer shutdown()

	shutdownCtrl, err := spawnCtrl(httpAddr, create, get, trace)
	if err != nil {
		return fmt.Errorf(
			"failed to spawn control server: %%w",
			err,
		)
	}
	defer shutdownCtrl()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	return nil
}

func spawnCtrl(
	httpAddr string,
	create func(string, string) (uint, bool, error),
	get func(string, string) (any, error),
	trace func(string) ([]platforms.Trace, error),
) (func(), error) {
	parts := strings.Split(httpAddr, ":")
	if len(parts) != 2 {
		return nil, fmt.Errorf(
			"invalid httpAddr format: %%s",
			httpAddr,
		)
	}

	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid port in httpAddr: %%w", err)
	}
	controlAddr := fmt.Sprintf("%%s:%%d", parts[0], port+1)

	mux := http.NewServeMux()

	mux.HandleFunc(
		"POST /control/isolates/{name}",
		func(w http.ResponseWriter, r *http.Request) {
			isolateName := r.PathValue("name")

			var req struct {
				FlowName string `+"`json:\"flowName\"`"+`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(
					w,
					"invalid request body",
					http.StatusBadRequest,
				)
				return
			}

			_, _, err := create(isolateName, req.FlowName)
			if err != nil {
				http.Error(
					w,
					err.Error(),
					http.StatusInternalServerError,
				)
				return
			}

			w.WriteHeader(http.StatusCreated)
		},
	)

	mux.HandleFunc(
		"GET /control/isolates/{name}/vars/{varName}",
		func(w http.ResponseWriter, r *http.Request) {
			isolateName := r.PathValue("name")
			varName := r.PathValue("varName")

			value, err := get(isolateName, varName)
			if err != nil {
				http.Error(
					w,
					err.Error(),
					http.StatusInternalServerError,
				)
				return
			}

			w.Header().Set("Content-Type", "application/octet-stream")
			wrapper := struct{ Value any }{Value: value}
			gob.NewEncoder(w).Encode(&wrapper)
		},
	)

	mux.HandleFunc(
		"GET /control/isolates/{name}/traces",
		func(w http.ResponseWriter, r *http.Request) {
			isolateName := r.PathValue("name")

			traces, err := trace(isolateName)
			if err != nil {
				http.Error(
					w,
					err.Error(),
					http.StatusInternalServerError,
				)
				return
			}

			w.Header().Set("Content-Type", "application/octet-stream")
			wrapper := struct{ Value []platforms.Trace }{Value: traces}
			gob.NewEncoder(w).Encode(&wrapper)
		},
	)

	mux.HandleFunc(
		"GET /health",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode("healthy")
		},
	)

	server := &http.Server{Addr: controlAddr, Handler: mux}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "control server error: %%v\n", err)
		}
	}()

	shutdown := func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			fmt.Fprintf(
				os.Stderr,
				"control server shutdown error: %%v\n",
				err,
			)
		}
	}

	return shutdown, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %%v\n", err)
		os.Exit(1)
	}
}
`,
		funcs.String(),
		progBlocks.String(),
		progMap.String(),
	)
}

func getVar(controlAddr string, isolateName string, varName string) (any, error) {
	controlURL := fmt.Sprintf(
		"http://%s/control/isolates/%s/vars/%s",
		controlAddr,
		isolateName,
		varName,
	)
	resp, err := http.Get(controlURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get var: %w", err)
	}
	defer resp.Body.Close()

	var wrapper struct{ Value any }
	err = gob.NewDecoder(resp.Body).Decode(&wrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to decode var response: %w", err)
	}

	return wrapper.Value, nil
}

func getTrace(controlAddr string, isolateName string) ([]platforms.Trace, error) {
	controlURL := fmt.Sprintf(
		"http://%s/control/isolates/%s/traces",
		controlAddr,
		isolateName,
	)
	resp, err := http.Get(controlURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get traces: %w", err)
	}
	defer resp.Body.Close()

	var wrapper struct{ Value []platforms.Trace }
	err = gob.NewDecoder(resp.Body).Decode(&wrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to decode traces response: %w", err)
	}

	return wrapper.Value, nil
}

func createIsolate(
	t *testing.T,
	controlAddr string,
	isolateName string,
	flowName string,
) {
	createURL := fmt.Sprintf("http://%s/control/isolates/%s", controlAddr, isolateName)
	createBody := fmt.Sprintf(`{"flowName":"%s"}`, flowName)

	resp, err := http.Post(createURL, "application/json", strings.NewReader(createBody))
	if err != nil {
		t.Fatalf("failed to create isolate: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("failed to create isolate: status %d", resp.StatusCode)
	}

	time.Sleep(200 * time.Millisecond)
}

type TestContext struct {
	Vars map[string]any
}

func (tc *TestContext) SetVar(name string, value any) {
	tc.Vars[name] = value
}

func (tc *TestContext) GetVar(name string) any {
	return tc.Vars[name]
}

func (tc *TestContext) CreateChannel(args ...any) string {
	panic("channels are not implemented")
}

func (tc *TestContext) GenKey() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

func (tc *TestContext) MillisNow() int64 {
	return time.Now().UnixMilli()
}

func NewTestContext() platforms.Context {
	return &TestContext{Vars: make(map[string]any)}
}
