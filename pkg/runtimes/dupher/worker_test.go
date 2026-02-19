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
			name: "even_odd_counter",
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
			name: "sleep_timer",
			source: map[string]string{"sleep_test.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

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
			name: "http_request",
			source: map[string]string{
				"respstruct.go": `package main

type HealthResp struct {
	Status string
}
`,
				"http_request_test.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func HttpRequestTest() {
	var responseData []byte
	var err error
	var resp HealthResp
	var status string = ""
	var success bool = false
	var fail bool = false

	url := "http://localhost:18766/health"
	responseData, err = prelude.HttpRequest("GET", url, map[string]string{}, []byte{})
	resp, err = prelude.JsonUnmarshal[HealthResp](responseData)
	status = resp.Status

	if err == nil {
		success = true
	}

	if err != nil {
		fail = true
	}
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 500 * time.Millisecond,
					wantVars: map[string]any{
						"status":  "healthy",
						"success": true,
						"fail":    false,
					},
				},
			},
			wantTraces: []platforms.Trace{
				{
					Key:        "http://localhost:18766/health",
					BeforePC:   6,
					Terminated: true,
				},
			},
		},
	}

	nameMap, httpAddr, controlAddr, shutdown, err := spawnBinary(tests)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdown()

	runTestTable(t, tests, func(t *testing.T, test workerTestCase) {
		flowName := nameMap[test.name]
		isolateName := fmt.Sprintf("%s-%d", flowName, rand.Int63())
		runWorkerTest(t, test, isolateName, flowName, httpAddr, controlAddr)
	})
}
