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

func CounterSpec() {
	var evenCount int = 0
	var oddCount int = 0

	for {
		requestData := prelude.HttpListen("POST", "/numbers")

		numbers, err := prelude.JsonUnmarshal[[]int](requestData)
		_ = err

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
			name:     "http_listen_excl_write_resp",
			flowName: "EchoExcl",
			source: map[string]string{"echoexcl.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func EchoExclSpec() {
	var count int = 0

	for {
		data, w := prelude.HttpListenExcl("POST", "/echo_excl")

		count = count + 1

		w(201, data)
	}
}
`},
			steps: []workerTestStep{
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/echo_excl",
						body:       "hello",
						wantStatus: 201,
						wantBody:   "hello",
					},
					wantVars: map[string]any{"count": 1},
				},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/echo_excl",
						body:       "world",
						wantStatus: 201,
						wantBody:   "world",
					},
					wantVars: map[string]any{"count": 2},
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

func SleepTestSpec() {
	var counter int = 0
	counter = 1
	prelude.Sleep(1 * time.Second)
	counter = 2
	prelude.Sleep(1 * time.Second)
	counter = 3
	_ = counter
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

func HttpRequestTestSpec() {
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

func ImpureHttpRequestTestSpec() {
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
			name:     "http_request_body",
			flowName: "EchoRequestTest",
			source: map[string]string{
				"echorequestflow.ds.go": `package main

import "github.com/RainingComputers/deepslate/prelude"

func EchoRequestTestSpec() {
	var body []byte
	var err error
	body, err = prelude.JsonMarshal(42)
	_ = err

	url := "http://localhost:18766/echo"
	var responseData []byte
	responseData, err = prelude.HttpRequest("POST", url, map[string]string{}, body)

	value, err := prelude.JsonUnmarshal[int](responseData)
	_ = err
	_ = value
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 500 * time.Millisecond,
					wantVars: map[string]any{
						"value": 42,
					},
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

func ImpureVoidTestSpec() {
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

func ChildFlowSpec() {
	requestData := prelude.HttpListen("POST", "/child")
	_ = requestData
}
`,
				"parent.ds.go": `package main

func ParentFlowSpec() {
	var x int = 10
	go ChildFlowSpec()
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
		{
			name:     "waitgroup",
			flowName: "WgParentFlow",
			source: map[string]string{
				"childwga.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
)

func ChildWgFlowASpec(wg sync.WaitGroup) {
	requestData := prelude.HttpListen("POST", "/child_wg_a")
	_ = requestData
	wg.Done()
}
`,
				"childwgb.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
)

func ChildWgFlowBSpec(wg sync.WaitGroup) {
	requestData := prelude.HttpListen("POST", "/child_wg_b")
	_ = requestData
	wg.Done()
}
`,
				"wgparent.ds.go": `package main

import "sync"

func WgParentFlowSpec() {
	var wg sync.WaitGroup
	wg.Add(2)
	go ChildWgFlowASpec(wg)
	go ChildWgFlowBSpec(wg)
	wg.Wait()
	completed := 1
	_ = completed
}
`,
			},
			steps: []workerTestStep{
				{sleep: 3 * time.Second},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/child_wg_a",
						body:       "{}",
						wantStatus: 200,
					},
				},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/child_wg_b",
						body:       "{}",
						wantStatus: 200,
					},
				},
				{sleep: 3 * time.Second, wantVars: map[string]any{"completed": 1}},
			},
		},
		{
			name:     "channel",
			flowName: "ChanParentFlow",
			source: map[string]string{
				"chanutils.go": `package main

import "fmt"

//deepslate:impure
func FormatRoute(value int) string {
	return fmt.Sprintf("/get/%d", value)
}
`,
				"childchan.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
)

func ChildChanFlowSpec(ch chan int, wg sync.WaitGroup) {
	value := (<-ch)
	route := FormatRoute(value)
	requestData := prelude.HttpListen("GET", route)
	_ = requestData
	wg.Done()
}
`,
				"chanparent.ds.go": `package main

import "sync"

func ChanParentFlowSpec() {
	ch := make(chan int)
	ch <- 1
	ch <- 2
	var wg sync.WaitGroup
	wg.Add(2)
	go ChildChanFlowSpec(ch, wg)
	go ChildChanFlowSpec(ch, wg)
	wg.Wait()
	completed := 1
	_ = completed
}
`,
			},
			steps: []workerTestStep{
				{sleep: 3 * time.Second},
				{
					request: &httpRequest{
						method:     "GET",
						path:       "/get/1",
						body:       "",
						wantStatus: 200,
					},
				},
				{
					request: &httpRequest{
						method:     "GET",
						path:       "/get/2",
						body:       "",
						wantStatus: 200,
					},
				},
				{sleep: 3 * time.Second, wantVars: map[string]any{"completed": 1}},
			},
		},
		{
			name:     "mutex",
			flowName: "MutexParentFlow",
			source: map[string]string{
				"childmutex.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
)

func ChildMutexFlowSpec(mu sync.Mutex, ch chan int) {
	mu.Lock()
	requestData := prelude.HttpListen("POST", "/mutex_child")
	_ = requestData
	ch <- 1
	mu.Unlock()
}
`,
				"mutexparent.ds.go": `package main

import "sync"

func MutexParentFlowSpec() {
	var mu sync.Mutex
	ch := make(chan int)
	go ChildMutexFlowSpec(mu, ch)
	go ChildMutexFlowSpec(mu, ch)
	r1 := (<-ch)
	r2 := (<-ch)
	_ = r1
	_ = r2
}
`,
			},
			steps: []workerTestStep{
				{sleep: 3 * time.Second},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/mutex_child",
						body:       "{}",
						wantStatus: 200,
					},
				},
				{sleep: 3 * time.Second},
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/mutex_child",
						body:       "{}",
						wantStatus: 200,
					},
				},
				{sleep: 3 * time.Second, wantVars: map[string]any{"r1": 1, "r2": 1}},
			},
		},
		{
			name:     "select_channel",
			flowName: "SelectParentFlow",
			source: map[string]string{
				"selectchildfast.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
	"time"
)

func SelectChildFastSpec(ch chan int, wg sync.WaitGroup) {
	prelude.Sleep(1 * time.Second)
	ch <- 1
	wg.Done()
}
`,
				"selectchildslow.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
	"time"
)

func SelectChildSlowSpec(ch chan int, wg sync.WaitGroup) {
	prelude.Sleep(5 * time.Second)
	ch <- 2
	wg.Done()
}
`,
				"selectparent.ds.go": `package main

import "sync"

func SelectParentFlowSpec() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)
	go SelectChildFastSpec(ch1, wg)
	go SelectChildSlowSpec(ch2, wg)
	var result int = 0
	select {
	case x := <-ch1:
		result = x
	case y := <-ch2:
		result = y
	}
	_ = result
	wg.Wait()
}
`,
			},
			steps: []workerTestStep{
				{sleep: 3 * time.Second, wantVars: map[string]any{"result": 1}},
				{sleep: 5 * time.Second},
			},
		},
		{
			name:     "http_listen_with_timeout_expires",
			flowName: "TimeoutMainFlow",
			source: map[string]string{"timeoutmain.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutMainFlowSpec() {
	data, err := prelude.HttpListenWithTimeout("POST", "/timeout_never", 1*time.Second)
	var timedOut int = 0
	if err != nil {
		timedOut = 1
	}
	_ = data
	_ = timedOut
}
`},
			steps: []workerTestStep{
				{sleep: 2 * time.Second, wantVars: map[string]any{"timedOut": 1}},
			},
		},
		{
			name:     "http_listen_with_timeout_success",
			flowName: "TimeoutSuccessFlow",
			source: map[string]string{"timeoutsuccess.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutSuccessFlowSpec() {
	data, err := prelude.HttpListenWithTimeout("POST", "/timeout_ok", 60*time.Second)
	var got int = 0
	if err == nil {
		got = 1
	}
	_ = data
	_ = got
}
`},
			steps: []workerTestStep{
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/timeout_ok",
						body:       "hi",
						wantStatus: 200,
					},
				},
				{sleep: 1 * time.Second, wantVars: map[string]any{"got": 1}},
			},
		},
		{
			name:     "http_listen_excl_with_timeout_success",
			flowName: "TimeoutExclSuccessFlow",
			source: map[string]string{"timeoutexclok.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutExclSuccessFlowSpec() {
	data, w, err := prelude.HttpListenExclWithTimeout(
		"POST", "/timeout_excl_ok", 60*time.Second)
	if err == nil {
		w(201, data)
	}
	_ = data
	_ = w
	_ = err
}
`},
			steps: []workerTestStep{
				{
					request: &httpRequest{
						method:     "POST",
						path:       "/timeout_excl_ok",
						body:       "hello",
						wantStatus: 201,
						wantBody:   "hello",
					},
				},
			},
		},
		{
			name:     "http_listen_excl_with_timeout_expires",
			flowName: "TimeoutExclMainFlow",
			source: map[string]string{"timeoutexclmain.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func TimeoutExclMainFlowSpec() {
	data, w, err := prelude.HttpListenExclWithTimeout(
		"POST", "/timeout_excl_never", 1*time.Second)
	var timedOut int = 0
	if err != nil {
		timedOut = 1
	}
	_ = data
	_ = w
	_ = timedOut
}
`},
			steps: []workerTestStep{
				{sleep: 2 * time.Second, wantVars: map[string]any{"timedOut": 1}},
			},
		},
		{
			name:     "flow_function_call",
			flowName: "CallerFlow",
			source: map[string]string{
				"adder.ds.go": `package main

func AdderSpec(a int, b int) int {
	result := a + b
	return result
}
`,
				"caller.ds.go": `package main

func CallerFlowSpec() {
	sum := AdderSpec(3, 5)
	_ = sum
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 3 * time.Second,
					wantVars: map[string]any{
						"sum": 8,
					},
				},
			},
		},
		{
			name:     "call_var_shadowing",
			flowName: "ShadowCallerFlow",
			source: map[string]string{
				"shadowinner.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func ShadowInnerSpec(seed int) int {
	shared := 99
	prelude.Sleep(3 * time.Second)
	return shared + seed
}
`,
				"shadowcaller.ds.go": `package main

func ShadowCallerFlowSpec() {
	shared := 1
	total := ShadowInnerSpec(1)
	_ = shared
	_ = total
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 2 * time.Second,
					wantVars: map[string]any{
						"shared": 99,
					},
				},
				{
					sleep: 4 * time.Second,
					wantVars: map[string]any{
						"shared": 1,
						"total":  100,
					},
				},
			},
		},
		{
			name:     "callee_error_halts_caller",
			flowName: "ErrCallerFlow",
			source: map[string]string{
				"errinner.ds.go": `package main

func ErrInnerSpec(a int) int {
	zero := 0
	return a / zero
}
`,
				"errcaller.ds.go": `package main

func ErrCallerFlowSpec() {
	var reached int = 0
	value := ErrInnerSpec(1)
	reached = 1
	_ = value
	_ = reached
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 3 * time.Second,
					wantVars: map[string]any{
						"reached": 0,
					},
				},
			},
		},
		{
			name:     "flow_function_call_no_return",
			flowName: "VoidCallerFlow",
			source: map[string]string{
				"voidchild.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func VoidChildSpec(a int, b int) {
	result := a + b
	prelude.Sleep(1 * time.Second)
	_ = result
}
`,
				"voidcaller.ds.go": `package main

func VoidCallerFlowSpec() {
	VoidChildSpec(3, 5)
	var done int = 1
	_ = done
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 3 * time.Second,
					wantVars: map[string]any{
						"done": 1,
					},
				},
			},
		},
		{
			name:     "child_flow_join_suspend",
			flowName: "JoinCallerFlow",
			source: map[string]string{
				"fetchchild.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func FetchChildSpec(url string) int {
	var result int = 0
	for {
		data, err := prelude.HttpRequest("GET", url, map[string]string{}, []byte{})
		_ = data
		_ = err
		result = 42
		if result == 42 {
			return result
		}
		prelude.Sleep(1 * time.Second)
	}
}
`,
				"joincaller.ds.go": `package main

func JoinCallerFlowSpec() {
	url := "http://localhost:18766/health"
	value := FetchChildSpec(url)
	_ = value
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 3 * time.Second,
					wantVars: map[string]any{
						"value": 42,
					},
				},
			},
		},
		{
			name:     "nested_call_stack_suspend",
			flowName: "StackCallerFlow",
			source: map[string]string{
				"stackinner.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"time"
)

func StackInnerSpec(a int) int {
	prelude.Sleep(4 * time.Second)
	return a + 1
}
`,
				"stackouter.ds.go": `package main

func StackOuterSpec(a int) int {
	inner := StackInnerSpec(a)
	return inner + 1
}
`,
				"stackcaller.ds.go": `package main

func StackCallerFlowSpec() {
	value := StackOuterSpec(1)
	_ = value
}
`,
			},
			steps: []workerTestStep{
				{
					sleep: 5 * time.Second,
					wantVars: map[string]any{
						"value": 3,
					},
				},
			},
		},
		{
			name:     "select_default",
			flowName: "SelectDefaultFlow",
			source: map[string]string{
				"selectdefault.ds.go": `package main

func SelectDefaultFlowSpec() {
	ch := make(chan int)
	var result int = 0
	select {
	case x := <-ch:
		result = x
	default:
		result = 99
	}
	_ = result
}
`,
			},
			steps: []workerTestStep{
				{sleep: 2 * time.Second, wantVars: map[string]any{"result": 99}},
			},
		},
		{
			name:     "select_second",
			flowName: "SelectSecondParentFlow",
			source: map[string]string{
				"selectsecondfast.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
	"time"
)

func SelectSecondFastSpec(ch chan int, wg sync.WaitGroup) {
	prelude.Sleep(1 * time.Second)
	ch <- 22
	wg.Done()
}
`,
				"selectsecondslow.ds.go": `package main

import (
	"github.com/RainingComputers/deepslate/prelude"
	"sync"
	"time"
)

func SelectSecondSlowSpec(ch chan int, wg sync.WaitGroup) {
	prelude.Sleep(5 * time.Second)
	ch <- 11
	wg.Done()
}
`,
				"selectsecondparent.ds.go": `package main

import "sync"

func SelectSecondParentFlowSpec() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)
	go SelectSecondSlowSpec(ch1, wg)
	go SelectSecondFastSpec(ch2, wg)
	var result int = 0
	select {
	case x := <-ch1:
		result = x
	case y := <-ch2:
		result = y
	}
	_ = result
	wg.Wait()
}
`,
			},
			steps: []workerTestStep{
				{sleep: 3 * time.Second, wantVars: map[string]any{"result": 22}},
				{sleep: 5 * time.Second},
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
