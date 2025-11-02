package dupher_test

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	dupher "github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms"
)

func TestWorkerEvenOddCounter(t *testing.T) {
	dburl := os.Getenv("TEST_DATABASE_URL")
	if dburl == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	counterName := fmt.Sprintf("test-counter-%d", rand.Int63())

	program := dupher.Program(dupher.Body(
		dupher.Sync(func(ctx dupher.Context) {
			ctx.SetVar("even_count", 0)
			ctx.SetVar("odd_count", 0)
		}),
		dupher.BodyLabeled("loop",
			dupher.HttpListen(
				func(ctx dupher.Context) string { return "POST" },
				func(ctx dupher.Context) string { return "/numbers" },
				func(ctx dupher.Context, data []byte, err error) {
					if err != nil {
						return
					}
					ctx.SetVar("request_data", data)
				},
			),
			dupher.JsonUnmarshal(
				func(ctx dupher.Context) []byte { return ctx.GetVar("request_data").([]byte) },
				func(ctx dupher.Context, numbers []int, err error) {
					if err != nil {
						return
					}
	
					var even_count, odd_count int
					if val := ctx.GetVar("even_count"); val != nil {
						switch v := val.(type) {
						case int:
							even_count = v
						case float64:
							even_count = int(v)
						}
					}
					if val := ctx.GetVar("odd_count"); val != nil {
						switch v := val.(type) {
						case int:
							odd_count = v
						case float64:
							odd_count = int(v)
						}
					}
					for _, num := range numbers {
						if num%2 == 0 {
							even_count++
						} else {
							odd_count++
						}
					}
					ctx.SetVar("even_count", even_count)
					ctx.SetVar("odd_count", odd_count)
				},
			),
			dupher.Goto("loop"),
		),
	))

	instructions := dupher.Compile(program)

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
	if int(evenCount.(float64)) != 3 {
		t.Errorf("expected even_count=3, got %v", evenCount)
	}
	if int(oddCount.(float64)) != 0 {
		t.Errorf("expected odd_count=0, got %v", oddCount)
	}

	makeRequest("[1, 3, 5, 7]")
	evenCount, _ = get(counterName, "even_count")
	oddCount, _ = get(counterName, "odd_count")
	if int(evenCount.(float64)) != 3 {
		t.Errorf("expected even_count=3, got %v", evenCount)
	}
	if int(oddCount.(float64)) != 4 {
		t.Errorf("expected odd_count=4, got %v", oddCount)
	}

	makeRequest("[10, 15, 20, 25, 30]")
	evenCount, _ = get(counterName, "even_count")
	oddCount, _ = get(counterName, "odd_count")
	if int(evenCount.(float64)) != 6 {
		t.Errorf("expected even_count=6, got %v", evenCount)
	}
	if int(oddCount.(float64)) != 6 {
		t.Errorf("expected odd_count=6, got %v", oddCount)
	}
}
