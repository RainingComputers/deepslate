package runtime_test

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func TestWorker(t *testing.T) {
	tests := []workerTestCase{
		{
			name:     "even_odd_counter",
			flowName: "Counter",
			source: map[string]string{"counter.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func Counter() {
	var evenCount int = 0
	var oddCount int = 0

	for {
		requestData, err := prelude.HttpListen("POST", "/numbers")
		if err != nil {
			return err
		}

		numbers, err := prelude.JsonUnmarshal[[]int](requestData)
		if err != nil {
			return err
		}

		for _, num := range numbers {
			if num%2 == 0 {
				evenCount = evenCount + 1
			} else {
				oddCount = oddCount + 1
			}
		}

	}
}
`},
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
			wantTraces: []platforms.Trace{
				{
					Key:        "/numbers",
					BeforePC:   2,
					Terminated: false,
				},
				{
					Key:        "/numbers",
					BeforePC:   2,
					Terminated: false,
				},
				{
					Key:        "/numbers",
					BeforePC:   2,
					Terminated: false,
				},
			},
		},
		{
			name:     "sleep_timer",
			flowName: "SleepTest",
			source: map[string]string{"sleepflow.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func SleepTest() {
	var counter int = 0
	counter = 1
	prelude.Sleep(1 * time.Second)
	counter = 2
	prelude.Sleep(1 * time.Second)
	counter = 3
}
`},
			steps: []workerTestStep{
				{
					sleep: 200 * time.Millisecond,
					wantVars: map[string]any{
						"counter": 1,
					},
				},
				{
					sleep: 1200 * time.Millisecond,
					wantVars: map[string]any{
						"counter": 2,
					},
				},
				{
					sleep: 1200 * time.Millisecond,
					wantVars: map[string]any{
						"counter": 3,
					},
				},
			},
			wantTraces: []platforms.Trace{
				{
					BeforePC:   2,
					Terminated: false,
				},
				{
					BeforePC:   4,
					Terminated: true,
				},
			},
		},
		{
			name:     "http_request",
			flowName: "HttpRequestTest",
			source: map[string]string{
				"utils.go": `package main

type HealthResponse struct {
	Status string
	Code   int
}

//deepslate:pure
func GetStatus(resp HealthResponse) string {
	return resp.Status
}
`,
				"httprequestflow.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func HttpRequestTest() {
	var responseData []byte
	var err error

	url := "http://localhost:18766/health"
	responseData, err = prelude.HttpRequest("GET", url, map[string]string{}, []byte{})
	resp, err := prelude.JsonUnmarshal[HealthResponse](responseData)
	status := GetStatus(resp)
	_ = err
	_ = status
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 500 * time.Millisecond,
					wantVars: map[string]any{
						"status": "healthy",
					},
				},
			},
			wantTraces: []platforms.Trace{
				{
					Key:        "http://localhost:18766/health",
					BeforePC:   3,
					Terminated: true,
				},
			},
		},
		{
			name:     "impure_http_request",
			flowName: "ImpureHttpRequestTest",
			source: map[string]string{
				"impureutils.go": `package main

import (
	"encoding/json"
	"io"
	"net/http"
)

//deepslate:impure
func GetHealthStatus(url string) string {
	resp, err := http.Get(url)
	if err != nil {
		return "error"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "error"
	}

	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "error"
	}

	status, ok := result["Status"].(string)
	if !ok {
		return "error"
	}

	return status
}
`,
				"impurehttprequestflow.ds.go": `package main

func ImpureHttpRequestTest() {
	status := GetHealthStatus("http://localhost:18766/health")
	_ = status
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 500 * time.Millisecond,
					wantVars: map[string]any{
						"status": "healthy",
					},
				},
			},
			wantTraces: []platforms.Trace{
				{
					BeforePC:   0,
					Terminated: true,
				},
			},
		},
		{
			name:     "flow_with_args",
			flowName: "Add",
			source: map[string]string{"add.ds.go": `package main

func AddSpec(a int, b int) {
	res := a + b
	_ = res
}
`},
			flowargs: map[string]any{"a": 3, "b": 5},
			steps: []workerTestStep{
				{
					sleep: 200 * time.Millisecond,
					wantVars: map[string]any{
						"res": 8,
					},
				},
			},
		},
		{
			name:     "impure_void",
			flowName: "ImpureVoidTest",
			source: map[string]string{
				"impurevoidutils.go": `package main

//deepslate:impure
func Noop() {
}
`,
				"impurevoidflow.ds.go": `package main

func ImpureVoidTest() {
	var x int = 1
	Noop()
	x = 2
	_ = x
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 200 * time.Millisecond,
					wantVars: map[string]any{
						"x": 2,
					},
				},
			},
			wantTraces: []platforms.Trace{
				{
					BeforePC:   1,
					Terminated: true,
				},
			},
		},
		{
			name:     "sub_program_spawn",
			flowName: "ParentFlow",
			source: map[string]string{
				"child.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func ChildFlow() {
	requestData, err := prelude.HttpListen("POST", "/child")
	if err != nil {
		return err
	}
	_ = requestData
}
`,
				"parent.ds.go": `package main

func ParentFlow() {
	var x int = 10
	go ChildFlow()
	_ = x
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 2 * time.Second,
					wantVars: map[string]any{
						"x": 10,
					},
				},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/child",
						body:       "{}",
						wantStatus: 200,
					},
				},
			},
		},
	}

	httpAddr, controlAddr, shutdown, err := spawnBinary(tests)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdown()

	runTestTable(t, tests, func(t *testing.T, test workerTestCase) {
		isolateName := fmt.Sprintf("%s-%d", test.flowName, rand.Int63())
		runWorkerTest(t, test, isolateName, test.flowName, httpAddr, controlAddr)
	})
}
