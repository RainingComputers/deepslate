package dupher_test

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"plugin"
	"strings"
	"testing"
	"time"
	"unicode"

	dupher "github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestWorkerEvenOddCounter(t *testing.T) {
	ctx := context.Background()

	postgresContainer, dburl, err := startPostgresContainer(ctx)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}
	defer func() {
		if err := tc.TerminateContainer(postgresContainer); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	}()

	counterName := fmt.Sprintf("test-counter-%d", rand.Int63())

	dupherSource := `package main

func Counter() {
	var even_count int = 0
	var odd_count int = 0

	for {
		var request_data []byte
		var err error
		request_data, err = HttpListen("POST", "/numbers")

		var numbers []int
		numbers, err = JsonUnmarshal(request_data)

		for _, num := range numbers {
			if num % 2 == 0 {
				even_count = even_count + 1
			} else {
				odd_count = odd_count + 1
			}
		}
	}
}
`

	instructions, err := compileDupher(dupherSource)
	if err != nil {
		t.Fatal(err)
	}

	platform, err := platforms.NewPostgres(dburl, "localhost:18765", 50, 5)
	if err != nil {
		t.Fatal(err)
	}

	programs := map[string][]dupher.Instruction{
		"counter": instructions,
	}

	create, get, shutdown, err := dupher.SpawnWorkers(2, platform, programs)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdown()

	_, exists, err := create(counterName, "counter")
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("workflow should not exist")
	}

	time.Sleep(200 * time.Millisecond)

	makeRequest := func(numbers string) {
		resp, err := http.Post(
			"http://localhost:18765/numbers",
			"application/json",
			strings.NewReader(numbers),
		)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		time.Sleep(200 * time.Millisecond)
	}

	makeRequest("[2, 4, 6]")
	evenCount, _ := get(counterName, "even_count")
	oddCount, _ := get(counterName, "odd_count")
	if evenCount.(int) != 3 {
		t.Errorf("expected even_count=3, got %v", evenCount)
	}
	if oddCount.(int) != 0 {
		t.Errorf("expected odd_count=0, got %v", oddCount)
	}

	makeRequest("[1, 3, 5, 7]")
	evenCount, _ = get(counterName, "even_count")
	oddCount, _ = get(counterName, "odd_count")
	if evenCount.(int) != 3 {
		t.Errorf("expected even_count=3, got %v", evenCount)
	}
	if oddCount.(int) != 4 {
		t.Errorf("expected odd_count=4, got %v", oddCount)
	}

	makeRequest("[10, 15, 20, 25, 30]")
	evenCount, _ = get(counterName, "even_count")
	oddCount, _ = get(counterName, "odd_count")
	if evenCount.(int) != 6 {
		t.Errorf("expected even_count=6, got %v", evenCount)
	}
	if oddCount.(int) != 6 {
		t.Errorf("expected odd_count=6, got %v", oddCount)
	}
}

func startPostgresContainer(ctx context.Context) (*postgres.PostgresContainer, string, error) {
	postgresContainer, err := postgres.Run(ctx,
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

	dburl, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, "", err
	}

	return postgresContainer, dburl, nil
}

func compileDupher(source string) ([]dupher.Instruction, error) {
	tokens := dupher.Tokenize(source)

	ast, err := dupher.Parse(tokens, source)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	goCode, err := dupher.Transpile(*ast)
	if err != nil {
		return nil, fmt.Errorf("transpile error: %w", err)
	}

	if len(ast.Decls) == 0 {
		return nil, fmt.Errorf("no function declaration found")
	}
	if len(ast.Decls) > 1 {
		return nil, fmt.Errorf("only one function declaration is allowed, found %d", len(ast.Decls))
	}

	funcDecl, ok := ast.Decls[0].(*dupher.FuncDeclNode)
	if !ok {
		return nil, fmt.Errorf("expected function declaration")
	}
	funcName := funcDecl.Name

	if funcName == "" || !unicode.IsUpper(rune(funcName[0])) {
		return nil, fmt.Errorf("function name %q must start with a capital letter to be exported", funcName)
	}

	tmpDir, err := os.MkdirTemp("", "dupher-test-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working dir: %w", err)
	}
	dupherRoot := filepath.Dir(wd)

	mainGoMod, err := os.ReadFile(filepath.Join(dupherRoot, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("read main go.mod: %w", err)
	}

	goMod := strings.Replace(string(mainGoMod), "module github.com/RainingComputers/dupher", "module testplugin", 1)
	goMod += fmt.Sprintf("\nreplace github.com/RainingComputers/dupher => %s\n", dupherRoot)
	goMod += "require github.com/RainingComputers/dupher v0.0.0\n"

	err = os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644)
	if err != nil {
		return nil, fmt.Errorf("write go.mod: %w", err)
	}

	mainGoSum, err := os.ReadFile(filepath.Join(dupherRoot, "go.sum"))
	if err == nil {
		err = os.WriteFile(filepath.Join(tmpDir, "go.sum"), mainGoSum, 0644)
		if err != nil {
			return nil, fmt.Errorf("write go.sum: %w", err)
		}
	}

	sourceFile := filepath.Join(tmpDir, "program.go")
	err = os.WriteFile(sourceFile, []byte(goCode), 0644)
	if err != nil {
		return nil, fmt.Errorf("write source file: %w", err)
	}

	pluginFile := filepath.Join(tmpDir, "program.so")
	cmd := exec.Command("go", "build", "-buildmode=plugin", "-o", pluginFile, sourceFile)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("build plugin: %w\nOutput: %s", err, string(output))
	}

	p, err := plugin.Open(pluginFile)
	if err != nil {
		return nil, fmt.Errorf("open plugin: %w", err)
	}

	sym, err := p.Lookup(funcName)
	if err != nil {
		return nil, fmt.Errorf("lookup %s function: %w", funcName, err)
	}

	flowFunc, ok := sym.(func() dupher.ProgramBlock)
	if !ok {
		return nil, fmt.Errorf("%s has wrong type: %T", funcName, sym)
	}

	programBlock := flowFunc()

	instructions := dupher.Compile(programBlock)

	return instructions, nil
}
