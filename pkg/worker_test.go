package dupher_test

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestWorker(t *testing.T) {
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
		numbers, err = JsonUnmarshal[[]int](requestData)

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
