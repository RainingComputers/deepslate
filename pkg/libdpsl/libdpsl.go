package main

/*
#include <stdlib.h>
#include <stdint.h>

typedef int (*import_metadata_func)(void*, char*, char**, int*);

__attribute__((unused))
static int call_import_metadata_func(
	import_metadata_func fn,
	void* opaque,
	char* func_name,
	char** result,
	int* result_len
) {
    return fn(opaque, func_name, result, result_len);
}

typedef int (*spawn_child_fn_func)(
	void* opaque,
	char* name,
	char* program,
	char* args_data,
	int args_len,
	uint64_t txn_id,
	char** err_out
);

__attribute__((unused))
static int call_spawn_child_fn_func(
	spawn_child_fn_func fn,
	void* opaque,
	char* name,
	char* program,
	char* args_data,
	int args_len,
	uint64_t txn_id,
	char** err_out
) {
    return fn(
		opaque, name, program,
		args_data, args_len, txn_id, err_out
	);
}
*/
import "C"

import (
	"context"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/RainingComputers/deepslate/pkg/inspector"
	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/RainingComputers/deepslate/pkg/platforms/postgres"
	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dython"
	"github.com/vmihailenco/msgpack/v5"
)

//export DSTranspilePython
func DSTranspilePython(
	source *C.char,
	metadataFunc C.import_metadata_func,
	opaque unsafe.Pointer,
	result **C.char,
	errOut **C.char,
) C.int {
	sourceStr := C.GoString(source)

	tokens := dython.Tokenize(sourceStr)

	ast, err := dython.Parse(tokens, sourceStr)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	output, err := dython.Transpile(
		*ast, sourceStr, goMetadataFunc(metadataFunc, opaque),
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*result = C.CString(output)
	return 1
}

//export DSTranspileGo
func DSTranspileGo(
	source *C.char,
	dir *C.char,
	result **C.char,
	errOut **C.char,
) C.int {
	sourceStr := C.GoString(source)
	dirStr := C.GoString(dir)

	tokens := dupher.Tokenize(sourceStr)

	ast, err := dupher.Parse(tokens, sourceStr)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	output, err := dupher.Transpile(*ast, sourceStr, dirStr)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*result = C.CString(output)
	return 1
}

//export DSNewPostgres
func DSNewPostgres(
	id C.uint64_t,
	dburl *C.char,
	addr *C.char,
	interval C.uint64_t,
	timerRes C.uint64_t,
	limit C.uint64_t,
	handle *C.uint64_t,
	errOut **C.char,
) C.int {
	platform, err := postgres.NewPostgres(
		uint(id),
		C.GoString(dburl),
		C.GoString(addr),
		uint(interval),
		uint(timerRes),
		uint(limit),
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	h := storeHandle(platform)
	*handle = C.uint64_t(h)
	return 1
}

//export DSSpawnInspector
func DSSpawnInspector(
	platformHandle C.uint64_t,
	addr *C.char,
	shutdownHandle *C.uint64_t,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	shutdown := inspector.SpawnInspector(platform, C.GoString(addr))

	h := storeHandle(shutdown)
	*shutdownHandle = C.uint64_t(h)
	return 1
}

type listenHandle struct {
	ch          chan platforms.PlatformNotification
	shutdownCtx context.Context
	shutdown    context.CancelFunc
}

type ackHandle struct {
	ack     func(any, error)
	writeID uint64
}

//export DSPlatformListen
func DSPlatformListen(
	platformHandle C.uint64_t,
	parallelism C.uint64_t,
	spawnChildFn C.spawn_child_fn_func,
	spawnChildFnOpaque unsafe.Pointer,
	listenHandleOut *C.uint64_t,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	shutdownCtx, shutdown := context.WithCancel(context.Background())

	ch, err := platform.Listen(
		uint(parallelism), goSpawnChildFn(spawnChildFn, spawnChildFnOpaque), shutdownCtx,
	)
	if err != nil {
		shutdown()
		setError(errOut, err)
		return 0
	}

	lh := &listenHandle{
		ch:          ch,
		shutdownCtx: shutdownCtx,
		shutdown:    shutdown,
	}

	h := storeHandle(lh)
	*listenHandleOut = C.uint64_t(h)
	return 1
}

//export DSPlatformAllocate
func DSPlatformAllocate(
	platformHandle C.uint64_t,
	allocID *C.uint64_t,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	id, err := platform.Allocate()
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*allocID = C.uint64_t(id)
	return 1
}

func deserStack(
	pcBytes *C.char, pcLen C.int,
	lineBytes *C.char, lineLen C.int,
	tickBytes *C.char, tickLen C.int,
	programBytes *C.char, programLen C.int,
	sourceBytes *C.char, sourceLen C.int,
	contextBytes *C.char, contextLen C.int,
) ([]int, []int, []int, []string, []string, []platforms.Context, error) {
	pc, err := platforms.DeserIntList(
		C.GoBytes(unsafe.Pointer(pcBytes), C.int(pcLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	line, err := platforms.DeserIntList(
		C.GoBytes(unsafe.Pointer(lineBytes), C.int(lineLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	tick, err := platforms.DeserIntList(
		C.GoBytes(unsafe.Pointer(tickBytes), C.int(tickLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	program, err := platforms.DeserStrList(
		C.GoBytes(unsafe.Pointer(programBytes), C.int(programLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	source, err := platforms.DeserStrList(
		C.GoBytes(unsafe.Pointer(sourceBytes), C.int(sourceLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	ctx, err := platforms.DeserCtxList(
		C.GoBytes(unsafe.Pointer(contextBytes), C.int(contextLen)),
	)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	return pc, line, tick, program, source, ctx, nil
}

//export DSPlatformSpawn
func DSPlatformSpawn(
	platformHandle C.uint64_t,
	pcBytes *C.char,
	pcLen C.int,
	lineBytes *C.char,
	lineLen C.int,
	tickBytes *C.char,
	tickLen C.int,
	programBytes *C.char,
	programLen C.int,
	sourceBytes *C.char,
	sourceLen C.int,
	contextBytes *C.char,
	contextLen C.int,
	eventsBytes *C.char,
	eventsLen C.int,
	errMsg *C.char,
	name *C.char,
	lang *C.char,
	allocID C.uint64_t,
	txnID *C.uint64_t,
	idOut *C.uint64_t,
	existsOut *C.int,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	eventsSer := C.GoBytes(unsafe.Pointer(eventsBytes), C.int(eventsLen))
	events, err := platforms.DeserEvents(eventsSer)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	pc, line, tick, program, source, ctx, err := deserStack(
		pcBytes, pcLen, lineBytes, lineLen, tickBytes, tickLen,
		programBytes, programLen, sourceBytes, sourceLen,
		contextBytes, contextLen,
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	var isolateErr error
	errMsgStr := C.GoString(errMsg)
	if errMsgStr != "" {
		isolateErr = &FFIWorkerError{Message: errMsgStr}
	}

	var txn any
	if txnID != nil {
		txn, ok = getHandle[any](uint64(*txnID))
		if !ok {
			setError(errOut, nil)
			return 0
		}
	}

	id, exists, err := platform.Spawn(
		pc,
		line,
		tick,
		program,
		source,
		ctx,
		events,
		isolateErr,
		C.GoString(name),
		C.GoString(lang),
		uint(allocID),
		txn,
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*idOut = C.uint64_t(id)
	if exists {
		*existsOut = 1
	} else {
		*existsOut = 0
	}

	return 1
}

//export DSPlatformUpdate
func DSPlatformUpdate(
	platformHandle C.uint64_t,
	notificationBytes *C.char,
	notificationLen C.int,
	isolateID C.uint64_t,
	pcBytes *C.char,
	pcLen C.int,
	lineBytes *C.char,
	lineLen C.int,
	tickBytes *C.char,
	tickLen C.int,
	programBytes *C.char,
	programLen C.int,
	sourceBytes *C.char,
	sourceLen C.int,
	contextBytes *C.char,
	contextLen C.int,
	eventsBytes *C.char,
	eventsLen C.int,
	errMsg *C.char,
	txnOut *C.uint64_t,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	notificationSer := C.GoBytes(
		unsafe.Pointer(notificationBytes),
		C.int(notificationLen),
	)
	notification, err := platforms.DeserNotification(notificationSer)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	eventsSer := C.GoBytes(unsafe.Pointer(eventsBytes), C.int(eventsLen))
	events, err := platforms.DeserEvents(eventsSer)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	pc, line, tick, program, source, ctx, err := deserStack(
		pcBytes, pcLen, lineBytes, lineLen, tickBytes, tickLen,
		programBytes, programLen, sourceBytes, sourceLen,
		contextBytes, contextLen,
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	var isolateErr error
	errMsgStr := C.GoString(errMsg)
	if errMsgStr != "" {
		isolateErr = &FFIWorkerError{Message: errMsgStr}
	}

	txn, err := platform.Update(
		notification, pc, line, tick, program, source, ctx, events, isolateErr,
	)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	txnID := storeHandle(txn)

	*txnOut = C.uint64_t(txnID)
	return 1
}

//export DSPlatformGetVar
func DSPlatformGetVar(
	platformHandle C.uint64_t,
	name *C.char,
	varName *C.char,
	resultOut **C.char,
	resultLen *C.int,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	value, err := platform.GetVar(C.GoString(name), C.GoString(varName))
	if err != nil {
		setError(errOut, err)
		return 0
	}

	data, err := msgpack.Marshal(value)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*resultOut = C.CString(string(data))
	*resultLen = C.int(len(data))
	return 1
}

//export DSPlatformGetTrace
func DSPlatformGetTrace(
	platformHandle C.uint64_t,
	name *C.char,
	resultOut **C.char,
	resultLen *C.int,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	traces, err := platform.GetTrace(C.GoString(name))
	if err != nil {
		setError(errOut, err)
		return 0
	}

	data, err := msgpack.Marshal(traces)
	if err != nil {
		setError(errOut, err)
		return 0
	}

	*resultOut = C.CString(string(data))
	*resultLen = C.int(len(data))
	return 1
}

//export DSListenRecv
func DSListenRecv(
	listenHandleID C.uint64_t,
	resultOut **C.char,
	resultLen *C.int,
	errOut **C.char,
) C.int {
	lh, ok := getHandle[*listenHandle](uint64(listenHandleID))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	select {
	case notification := <-lh.ch:
		writeID := uint64(0)
		notify, ok := notification.Notify.(platforms.HttpListenExclEventNotify)
		if ok && notify.Write != nil {
			writeID = storeHandle(notify.Write)
		}

		ackID := storeHandle(ackHandle{ack: notification.Ack, writeID: writeID})

		data, err := platforms.SerNotification(ackID, writeID, notification)
		if err != nil {
			setError(errOut, err)
			return 0
		}

		*resultOut = C.CString(string(data))
		*resultLen = C.int(len(data))
		return 1

	case <-lh.shutdownCtx.Done():
		setError(errOut, &FFIWorkerError{Message: "shutdown"})
		return 0
	}
}

//export DSListenWrite
func DSListenWrite(
	writeID C.uint64_t,
	status C.int,
	dataBytes *C.char,
	dataLen C.int,
	errOut **C.char,
) C.int {
	write, ok := getHandle[func(int, []byte)](uint64(writeID))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	data := C.GoBytes(unsafe.Pointer(dataBytes), dataLen)

	write(int(status), data)
	return 1
}

//export DSListenAck
func DSListenAck(
	ackID C.uint64_t,
	txnID *C.uint64_t,
	errMsg *C.char,
	errOut **C.char,
) C.int {
	handle, ok := getHandle[ackHandle](uint64(ackID))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	deleteHandle(handle.writeID)
	deleteHandle(uint64(ackID))

	var txn any
	if txnID != nil {
		txn, ok = getHandle[any](uint64(*txnID))
		if !ok {
			setError(errOut, nil)
			return 0
		}

		deleteHandle(uint64(*txnID))
	}

	var ackErr error
	errMsgStr := C.GoString(errMsg)
	if errMsgStr != "" {
		ackErr = &FFIWorkerError{Message: errMsgStr}
	}

	handle.ack(txn, ackErr)
	return 1
}

//export DSCloseHandle
func DSCloseHandle(handle C.uint64_t) {
	id := uint64(handle)

	if lh, ok := getHandle[*listenHandle](id); ok {
		lh.shutdown()
		deleteHandle(id)
		return
	}

	if cancel, ok := getHandle[context.CancelFunc](id); ok {
		cancel()
		deleteHandle(id)
		return
	}

	if _, ok := getHandle[platforms.Platform](id); ok {
		deleteHandle(id)
		return
	}

	deleteHandle(id)
}

//export DSPlatformMaxStackDepth
func DSPlatformMaxStackDepth(
	platformHandle C.uint64_t,
	depthOut *C.int,
	errOut **C.char,
) C.int {
	platform, ok := getHandle[platforms.Platform](uint64(platformHandle))
	if !ok {
		setError(errOut, nil)
		return 0
	}

	*depthOut = C.int(platform.MaxStackDepth())
	return 1
}

var handleCounter uint64
var handles sync.Map

func storeHandle(obj any) uint64 {
	id := atomic.AddUint64(&handleCounter, 1)
	handles.Store(id, obj)

	return id
}

func getHandle[T any](id uint64) (T, bool) {
	v, ok := handles.Load(id)
	if !ok {
		var zero T
		return zero, false
	}

	val, ok := v.(T)
	return val, ok
}

func deleteHandle(id uint64) {
	handles.Delete(id)
}

func setError(errOut **C.char, err error) {
	if err == nil {
		*errOut = C.CString("unknown error")
		return
	}

	*errOut = C.CString(err.Error())
}

func goMetadataFunc(
	metadataFunc C.import_metadata_func,
	opaque unsafe.Pointer,
) func(string) (transpilers.FuncMetadataOptional, error) {
	return func(funcName string) (transpilers.FuncMetadataOptional, error) {
		cFuncName := C.CString(funcName)
		defer C.free(unsafe.Pointer(cFuncName))

		var cResult *C.char
		var cResultLen C.int

		ok := C.call_import_metadata_func(
			metadataFunc, opaque, cFuncName, &cResult, &cResultLen,
		)
		defer C.free(unsafe.Pointer(cResult))
		if ok == 0 || cResult == nil {
			return transpilers.FuncMetadataOptional{},
				&FFIError{
					Message: "import metadata callback failed",
				}
		}

		data := C.GoBytes(
			unsafe.Pointer(cResult), cResultLen,
		)

		meta, err := transpilers.DeserFuncMetadataOptional(data)
		if err != nil {
			return transpilers.FuncMetadataOptional{},
				&FFIError{
					Message: "deserialize metadata",
					Err:     err,
				}
		}

		return meta, nil
	}
}

func goSpawnChildFn(
	spawnChildFnC C.spawn_child_fn_func,
	spawnChildFnOpaque unsafe.Pointer,
) func(string, string, []byte, any) error {
	return func(
		name string, program string,
		args []byte, txn any,
	) error {
		cName := C.CString(name)
		defer C.free(unsafe.Pointer(cName))

		cProgram := C.CString(program)
		defer C.free(unsafe.Pointer(cProgram))

		var argsData *C.char
		var argsLen C.int
		if len(args) > 0 {
			argsData = (*C.char)(C.CBytes(args))
			defer C.free(unsafe.Pointer(argsData))
			argsLen = C.int(len(args))
		}

		var txnID C.uint64_t
		if txn != nil {
			txnID = C.uint64_t(storeHandle(txn))
			defer deleteHandle(uint64(txnID))
		}

		var cErr *C.char
		ok := C.call_spawn_child_fn_func(
			spawnChildFnC, spawnChildFnOpaque,
			cName, cProgram, argsData, argsLen, txnID, &cErr,
		)
		if ok == 0 {
			errStr := C.GoString(cErr)
			C.free(unsafe.Pointer(cErr))

			return &FFIWorkerError{Message: errStr}
		}

		return nil
	}
}

func main() {}
