package runtime_test

import (
	"context"
	"encoding/gob"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"

	"github.com/RainingComputers/deepslate/pkg/platforms"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

type compilerTestCase struct {
	name       string
	prog       runtime.ProgramBlock
	wantInstrs []runtime.Instruction
}

type isolateTestCase struct {
	name  string
	prog  runtime.ProgramBlock
	steps []isolateTestStep
}

type isolateTestStep struct {
	notify     platforms.EventNotify
	wantDone   bool
	wantPC     int
	wantEvents int
	wantEnter  bool
	wantErr    bool
	wantErrMsg string
	wantVars   map[string]any
}

type workerTestCase struct {
	name       string
	flowName   string
	source     map[string]string
	flowargs   map[string]any
	steps      []workerTestStep
	wantTraces []platforms.Trace
}

type dsGoFile struct {
	goFileName string
	content    string
}

type workerTestStep struct {
	request  *httpRequest
	sleep    time.Duration
	wantVars map[string]any
}

type httpRequest struct {
	method     string
	path       string
	body       string
	wantStatus int
	wantBody   string
}

type testCase interface {
	getName() string
}

func (tc compilerTestCase) getName() string { return tc.name }
func (tc isolateTestCase) getName() string  { return tc.name }
func (tc workerTestCase) getName() string   { return tc.name }

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(tt.getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

func runCompilerTest(t *testing.T, tt compilerTestCase) {
	gotInstrs := runtime.Compile(tt.prog)

	if len(gotInstrs) != len(tt.wantInstrs) {
		t.Errorf(
			"instruction count mismatch got %d instructions want %d",
			len(gotInstrs),
			len(tt.wantInstrs),
		)
	}

	for i := range gotInstrs {
		if i >= len(tt.wantInstrs) {
			break
		}

		gotType := instrType(gotInstrs[i])
		wantType := instrType(tt.wantInstrs[i])
		if gotType != wantType {
			t.Errorf("instruction %d type mismatch got %q want %q", i, gotType, wantType)
		}

		if jumpInstr, ok := gotInstrs[i].(runtime.Jump); ok {
			wantJump := tt.wantInstrs[i].(runtime.Jump)
			if jumpInstr.Loc != wantJump.Loc {
				t.Errorf(
					"instruction %d jump location mismatch got %d want %d",
					i,
					jumpInstr.Loc,
					wantJump.Loc,
				)
			}
		}

		if branchInstr, ok := gotInstrs[i].(runtime.Branch); ok {
			wantBranch := tt.wantInstrs[i].(runtime.Branch)
			if branchInstr.No != wantBranch.No {
				t.Errorf(
					"instruction %d branch no mismatch got %d want %d",
					i,
					branchInstr.No,
					wantBranch.No,
				)
			}
		}
	}
}

func runIsolateTest(t *testing.T, tt isolateTestCase) {
	ctx := runtime.Context{Vars: make(map[string]any)}
	instr := runtime.Compile(tt.prog)
	iso := runtime.NewIsolate(ctx, instr, 0, 0)

	for i, step := range tt.steps {
		done, events, enter, err := iso.RunStep(step.notify)

		if step.wantErr {
			if err == nil {
				t.Fatalf("step %d expected error got nil", i)
			}

			if step.wantErrMsg != "" && err.Error() != step.wantErrMsg {
				t.Errorf(
					"step %d error mismatch got %q want %q",
					i,
					err.Error(),
					step.wantErrMsg,
				)
			}

			return
		}

		if err != nil {
			t.Fatalf("step %d unexpected error %v", i, err)
		}

		if done != step.wantDone {
			t.Errorf("step %d done mismatch got %v want %v", i, done, step.wantDone)
		}

		if iso.Pc() != step.wantPC {
			t.Errorf("step %d pc mismatch got %d want %d", i, iso.Pc(), step.wantPC)
		}

		if len(events) != step.wantEvents {
			t.Errorf(
				"step %d events count mismatch got %d want %d",
				i,
				len(events),
				step.wantEvents,
			)
		}

		if (enter != nil) != step.wantEnter {
			t.Errorf(
				"step %d enter mismatch got %v want %v",
				i,
				enter != nil,
				step.wantEnter,
			)
		}

		if step.wantVars != nil {
			for key, want := range step.wantVars {
				got := ctx.Vars[key]

				if got != want {
					t.Errorf("step %d var %s mismatch got %v want %v", i, key, got, want)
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
	spawnIsolate(t, controlAddr, isolateName, flowName, tc.flowargs)

	for stepIdx, step := range tc.steps {
		if step.request != nil {
			url := fmt.Sprintf("http://%s%s", httpAddr, step.request.path)

			req, err := http.NewRequest(
				step.request.method,
				url,
				strings.NewReader(step.request.body),
			)
			if err != nil {
				t.Fatalf("step %d failed to create request %v", stepIdx, err)
			}

			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("step %d failed to send request %v", stepIdx, err)
			}

			wantStatus := step.request.wantStatus
			if wantStatus != 0 && resp.StatusCode != wantStatus {
				t.Errorf(
					"step %d status code mismatch got %d want %d",
					stepIdx,
					resp.StatusCode,
					step.request.wantStatus,
				)
			}

			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("step %d failed to read response %v", stepIdx, err)
			}

			if step.request.wantBody != "" &&
				string(respBody) != step.request.wantBody {
				t.Errorf(
					"step %d response body mismatch got %s want %s",
					stepIdx,
					respBody,
					step.request.wantBody,
				)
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
					t.Errorf("step %d failed to get var %s %v", stepIdx, varName, err)
					continue
				}

				if gotValue != wantValue {
					t.Errorf(
						"step %d var %s mismatch got %v want %v",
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
			t.Errorf("failed to get traces %v", err)
			return
		}

		if len(gotTraces) != len(tc.wantTraces) {
			t.Errorf(
				"trace count mismatch got %d want %d",
				len(gotTraces),
				len(tc.wantTraces),
			)
			return
		}

		for i, wantTrace := range tc.wantTraces {
			gotTrace := gotTraces[i]

			traceMismatch := gotTrace.BeforePC != wantTrace.BeforePC ||
				gotTrace.Terminated != wantTrace.Terminated ||
				wantTrace.Key != "" && gotTrace.Key != wantTrace.Key

			if traceMismatch {
				t.Errorf("trace %d mismatch got %v want %v", i, gotTrace, wantTrace)
			}
		}
	}
}

func instrType(instr runtime.Instruction) string {
	switch instr.(type) {
	case runtime.Step:
		return "Step"
	case runtime.Branch:
		return "Branch"
	case runtime.Select:
		return "Select"
	case runtime.Exit:
		return "Exit"
	case runtime.Jump:
		return "Jump"
	case runtime.Nop:
		return "Nop"
	default:
		return "Unknown"
	}
}

func spawnBinary(
	tests []workerTestCase,
) (string, string, func(), error) {
	ctx := context.Background()

	pg, dburl, err := startPostgres(ctx)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to start postgres container %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "dupher-worker-test-*")
	if err != nil {
		testcontainers.TerminateContainer(pg)
		return "", "", nil, err
	}

	projectRoot := repoRoot()
	path, err := buildBinary(tests, tmpDir, projectRoot)
	if err != nil {
		os.RemoveAll(tmpDir)
		testcontainers.TerminateContainer(pg)
		return "", "", nil, err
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
		return "", "", nil, err
	}

	time.Sleep(2000 * time.Millisecond)

	cleanup := func() {
		cmd.Process.Signal(syscall.SIGINT)
		cmd.Wait()
		os.RemoveAll(tmpDir)
		testcontainers.TerminateContainer(pg)
	}

	return httpAddr, controlAddr, cleanup, nil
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
	projectRoot string,
) (string, error) {
	goFiles, dsGoFiles := collectSources(testCases)

	mainGoMod, err := os.ReadFile(filepath.Join(projectRoot, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("read main go.mod %w", err)
	}

	goMod := goModSource(string(mainGoMod), projectRoot)

	err = os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644)
	if err != nil {
		return "", fmt.Errorf("write go.mod %w", err)
	}

	mainGoSum, err := os.ReadFile(filepath.Join(projectRoot, "go.sum"))
	if err == nil {
		err = os.WriteFile(filepath.Join(tmpDir, "go.sum"), mainGoSum, 0644)
		if err != nil {
			return "", fmt.Errorf("write go.sum %w", err)
		}
	}

	for fileName, content := range goFiles {
		goFilePath := filepath.Join(tmpDir, fileName)
		err := os.WriteFile(goFilePath, []byte(content), 0644)
		if err != nil {
			return "", fmt.Errorf("write %s %w", fileName, err)
		}
	}

	var flowNames []string
	for _, dsGoFile := range dsGoFiles {
		transpiled, flowName, err := transpileFlow(dsGoFile.content, tmpDir)
		if err != nil {
			return "", err
		}

		goFilePath := filepath.Join(tmpDir, dsGoFile.goFileName)
		err = os.WriteFile(goFilePath, []byte(transpiled), 0644)
		if err != nil {
			return "", fmt.Errorf(
				"write %s %w", dsGoFile.goFileName, err,
			)
		}

		flowNames = append(flowNames, flowName)
	}

	binWrapper := binSource(flowNames)

	mainFile := filepath.Join(tmpDir, "main.go")
	err = os.WriteFile(mainFile, []byte(binWrapper), 0644)
	if err != nil {
		return "", fmt.Errorf("write main.go %w", err)
	}

	path := filepath.Join(tmpDir, "worker")
	cmd := exec.Command("go", "build", "-o", path, ".")
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("build binary %w output %s", err, string(output))
	}

	return path, nil
}

func collectSources(
	testCases []workerTestCase,
) (map[string]string, []dsGoFile) {
	goFiles := make(map[string]string)
	var dsGoFiles []dsGoFile

	for _, tc := range testCases {
		for fileName, content := range tc.source {
			goFiles[fileName] = content

			if strings.HasSuffix(fileName, ".ds.go") {
				goFileName := strings.TrimSuffix(
					fileName, ".ds.go",
				) + ".go"

				dsGoFiles = append(dsGoFiles, dsGoFile{
					goFileName: goFileName,
					content:    content,
				})
			}
		}
	}

	return goFiles, dsGoFiles
}

func transpileFlow(source string, dir string) (string, string, error) {
	tokens := dupher.Tokenize(source)

	ast, err := dupher.Parse(tokens, source)
	if err != nil {
		return "", "", fmt.Errorf("parse error %w", err)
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

	transpiled, err := dupher.Transpile(*ast, source, dir)
	if err != nil {
		return "", "", fmt.Errorf("transpile error %w", err)
	}

	funcDecl, ok := ast.Decls[0].(*dupher.FuncDeclNode)
	if !ok {
		return "", "", fmt.Errorf("expected function declaration")
	}

	flowName := strings.TrimSuffix(funcDecl.Name, "Spec")
	if flowName == "" || !unicode.IsUpper(rune(flowName[0])) {
		return "", "", fmt.Errorf(
			"function name %q must start with a capital letter to be exported",
			flowName,
		)
	}

	return transpiled, flowName, nil
}

func goModSource(mainGoMod string, projectRoot string) string {
	goMod := strings.Replace(
		mainGoMod,
		"module github.com/RainingComputers/deepslate",
		"module workerbin",
		1,
	)
	goMod += fmt.Sprintf(
		"\nreplace github.com/RainingComputers/deepslate => %s\n",
		projectRoot,
	)
	goMod += fmt.Sprintf(
		"replace github.com/RainingComputers/deepslate/prelude => %s\n",
		filepath.Join(projectRoot, "prelude"),
	)
	goMod += "require github.com/RainingComputers/deepslate v0.0.0\n"
	goMod += "require github.com/RainingComputers/deepslate/prelude v0.0.0\n"

	return goMod
}

func repoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	return filepath.Dir(filepath.Dir(filepath.Dir(wd)))
}

func binSource(flowNames []string) string {
	var progBlocks strings.Builder
	for i, flowName := range flowNames {
		if i > 0 {
			progBlocks.WriteString("\n\t")
		}

		progBlocks.WriteString(
			fmt.Sprintf(
				"programBlocks = append(programBlocks, %s())",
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
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	ds "github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/RainingComputers/deepslate/pkg/platforms/postgres"
)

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
		1,
		dburl,
		httpAddr,
		100,
		100,
		5,
	)
	if err != nil {
		return fmt.Errorf("failed to create platform: %%w", err)
	}

	var programBlocks []ds.ProgramBlock
	%s

	spawn, get, trace, shutdown, err := ds.SpawnWorkers(
		uint(parallelism),
		platform,
		programBlocks,
	)
	if err != nil {
		return fmt.Errorf("failed to spawn workers: %%w", err)
	}
	defer shutdown()

	shutdownCtrl, err := spawnCtrl(httpAddr, spawn, get, trace)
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
	spawn func(string, string, map[string]any) (uint, bool, error),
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
				FlowName string
				FlowArgs map[string]any
			}
			if err := gob.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(
					w,
					"invalid request body",
					http.StatusBadRequest,
				)
				return
			}

			flowArgs := req.FlowArgs
			if flowArgs == nil {
				flowArgs = map[string]any{}
			}

			_, _, err := spawn(isolateName, req.FlowName, flowArgs)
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
			json.NewEncoder(w).Encode(map[string]any{"Status": "healthy", "Code": 200})
		},
	)

	mux.HandleFunc(
		"POST /echo",
		func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.Write(body)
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
		progBlocks.String(),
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
		return nil, fmt.Errorf("failed to get var %w", err)
	}
	defer resp.Body.Close()

	var wrapper struct{ Value any }
	err = gob.NewDecoder(resp.Body).Decode(&wrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to decode var response %w", err)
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
		return nil, fmt.Errorf("failed to get traces %w", err)
	}
	defer resp.Body.Close()

	var wrapper struct{ Value []platforms.Trace }
	err = gob.NewDecoder(resp.Body).Decode(&wrapper)
	if err != nil {
		return nil, fmt.Errorf("failed to decode traces response %w", err)
	}

	return wrapper.Value, nil
}

func spawnIsolate(
	t *testing.T,
	controlAddr string,
	isolateName string,
	flowName string,
	flowargs map[string]any,
) {
	spawnURL := fmt.Sprintf(
		"http://%s/control/isolates/%s",
		controlAddr, isolateName,
	)

	reqBody := struct {
		FlowName string
		FlowArgs map[string]any
	}{
		FlowName: flowName,
		FlowArgs: flowargs,
	}

	var buf strings.Builder
	if err := gob.NewEncoder(&buf).Encode(&reqBody); err != nil {
		t.Fatalf("failed to encode spawn body %v", err)
	}

	resp, err := http.Post(
		spawnURL,
		"application/octet-stream",
		strings.NewReader(buf.String()),
	)
	if err != nil {
		t.Fatalf("failed to spawn isolate %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("failed to spawn isolate status %d", resp.StatusCode)
	}

	time.Sleep(200 * time.Millisecond)
}
