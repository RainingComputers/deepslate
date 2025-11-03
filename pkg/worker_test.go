package dupher_test

import (
	"context"
	"encoding/gob"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"

	dupher "github.com/RainingComputers/dupher/pkg"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestWorkerEvenOddCounter(t *testing.T) {
	tests := []workerTestCase{
		{
			name: "even_odd_counter",
			source: `package main

func Counter() {
	var evenCount int = 0
	var oddCount int = 0

	for {
		var requestData []byte
		var err error
		requestData, err = HttpListen("POST", "/numbers")

		var numbers []int
		numbers, err = JsonUnmarshal(requestData)

		for _, num := range numbers {
			if num % 2 == 0 {
				evenCount = evenCount + 1
			} else {
				oddCount = oddCount + 1
			}
		}
	}
}
`,
			steps: []workerTestStep{
				{
					request: &httpRequest{
						method: "POST",
						path:   "/numbers",
						body:   "[2, 4, 6]",
					},
					wantVars: map[string]any{
						"evenCount": 3,
						"oddCount":  0,
					},
				},
				{
					request: &httpRequest{
						method: "POST",
						path:   "/numbers",
						body:   "[1, 3, 5, 7]",
					},
					wantVars: map[string]any{
						"evenCount": 3,
						"oddCount":  4,
					},
				},
				{
					request: &httpRequest{
						method: "POST",
						path:   "/numbers",
						body:   "[10, 15, 20, 25, 30]",
					},
					wantVars: map[string]any{
						"evenCount": 6,
						"oddCount":  6,
					},
				},
			},
		},
	}

	nameMap, httpAddr, controlAddr, cleanup, err := spawnBinary(tests)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	runTestTable(t, tests, func(t *testing.T, test workerTestCase) {
		flowName := nameMap[test.name]
		isolateName := fmt.Sprintf("%s-%d", flowName, rand.Int63())
		runWorkerTest(t, test, isolateName, flowName, httpAddr, controlAddr)
	})
}

type workerTestCase struct {
	name   string
	source string
	steps  []workerTestStep
}

type workerTestStep struct {
	request  *httpRequest
	wantVars map[string]any
}

type httpRequest struct {
	method string
	path   string
	body   string
}

func runTestTable(
	t *testing.T,
	tests []workerTestCase,
	testFunc func(*testing.T, workerTestCase),
) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testFunc(t, tt)
		})
	}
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
		tc.TerminateContainer(pg)
		return nil, "", "", nil, err
	}

	path, nameMap, err := buildBinary(tests, tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		tc.TerminateContainer(pg)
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
		tc.TerminateContainer(pg)
		return nil, "", "", nil, err
	}

	time.Sleep(2000 * time.Millisecond)

	cleanup := func() {
		cmd.Process.Signal(syscall.SIGINT)
		cmd.Wait()
		os.RemoveAll(tmpDir)
		tc.TerminateContainer(pg)
	}

	return nameMap, httpAddr, controlAddr, cleanup, nil
}

func startPostgres(ctx context.Context) (*postgres.PostgresContainer, string, error) {
	pg, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("testpass"),
		tc.WithWaitStrategy(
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

	platform, err := platforms.NewPostgres(
		dburl,
		httpAddr,
		50,
		5,
	)
	if err != nil {
		return fmt.Errorf("failed to create platform: %%w", err)
	}

	programBlocks := make(map[string]du.ProgramBlock)
	%s

	programs := make(map[string][]du.Instruction)
	%s

	create, get, shutdown, err := du.SpawnWorkers(
		parallelism,
		platform,
		programs,
	)
	if err != nil {
		return fmt.Errorf("failed to spawn workers: %%w", err)
	}
	defer shutdown()

	shutdownCtrl, err := spawnCtrl(httpAddr, create, get)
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
