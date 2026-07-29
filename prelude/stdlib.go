package prelude

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/RainingComputers/deepslate/pkg/platforms"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
)

type Context = platforms.Context

//deepslate:block HttpListenImpl
func HttpListen(method, url string) []byte {
	panic("this is a stub function only to be used in .ds.go files")
}

func HttpListenImpl(
	line int,
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte),
) runtime.AwaitBlock {
	return runtime.Await(
		line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.HttpListenEvent{
				Method: method(ctx),
				Url:    url(ctx),
			}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			httpNotify, ok := notify.(platforms.HttpListenEventNotify)
			if !ok {
				return errors.New(
					"invalid event notify type for HttpListenEvent",
				)
			}

			ret(ctx, httpNotify.Response)
			return nil
		},
	)
}

//deepslate:block HttpListenExclImpl
func HttpListenExcl(method, url string) ([]byte, runtime.WriteRespFuncRef) {
	panic("this is a stub function only to be used in .ds.go files")
}

func HttpListenExclImpl(
	line int,
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte, runtime.WriteRespFuncRef),
) runtime.AwaitBlock {
	return runtime.Await(
		line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.HttpListenExclEvent{
				Method: method(ctx),
				Url:    url(ctx),
			}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			httpNotify, ok := notify.(platforms.HttpListenExclEventNotify)
			if !ok {
				return errors.New(
					"invalid event notify type for HttpListenExclEvent",
				)
			}

			ret(ctx, httpNotify.Response, httpNotify.Write)
			return nil
		},
	)
}

//deepslate:block HttpListenWithTimeoutImpl
func HttpListenWithTimeout(
	method, url string,
	timeout time.Duration,
) ([]byte, error) {
	panic("this is a stub function only to be used in .ds.go files")
}

func HttpListenWithTimeoutImpl(
	line int,
	method func(Context) string,
	url func(Context) string,
	timeout func(Context) time.Duration,
	ret func(Context, []byte, *string),
) runtime.AwaitBlock {
	return runtime.AwaitAll(
		line,
		runtime.NewFuture(
			func(ctx Context) (platforms.Event, error) {
				return platforms.HttpListenEvent{
					Method: method(ctx),
					Url:    url(ctx),
				}, nil
			},
			func(ctx Context, notify platforms.EventNotify) error {
				httpNotify, ok := notify.(platforms.HttpListenEventNotify)
				if !ok {
					return errors.New(
						"invalid event notify type for HttpListenEvent",
					)
				}

				ret(ctx, httpNotify.Response, nil)
				return nil
			},
		),
		runtime.NewFuture(
			func(ctx Context) (platforms.Event, error) {
				dur := timeout(ctx)
				expire := dur.Milliseconds() + ctx.MillisNow()
				key := "listen-timeout-" + dur.String() + "-" + ctx.GenKey()

				return platforms.TimerEvent{
					Id: key, Expire: uint64(expire),
				}, nil
			},
			func(ctx Context, notify platforms.EventNotify) error {
				_, ok := notify.(platforms.TimerEventNotify)
				if !ok {
					return errors.New(
						"invalid event notify type for TimerEvent",
					)
				}

				timedOut := "timeout"
				ret(ctx, nil, &timedOut)
				return nil
			},
		),
	)
}

//deepslate:block HttpListenExclWithTimeoutImpl
func HttpListenExclWithTimeout(
	method, url string,
	timeout time.Duration,
) ([]byte, runtime.WriteRespFuncRef, error) {
	panic("this is a stub function only to be used in .ds.go files")
}

func HttpListenExclWithTimeoutImpl(
	line int,
	method func(Context) string,
	url func(Context) string,
	timeout func(Context) time.Duration,
	ret func(Context, []byte, runtime.WriteRespFuncRef, *string),
) runtime.AwaitBlock {
	return runtime.AwaitAll(
		line,
		runtime.NewFuture(
			func(ctx Context) (platforms.Event, error) {
				return platforms.HttpListenExclEvent{
					Method: method(ctx),
					Url:    url(ctx),
				}, nil
			},
			func(ctx Context, notify platforms.EventNotify) error {
				httpNotify, ok := notify.(platforms.HttpListenExclEventNotify)
				if !ok {
					return errors.New(
						"invalid event notify type for HttpListenExclEvent",
					)
				}

				ret(ctx, httpNotify.Response, httpNotify.Write, nil)
				return nil
			},
		),
		runtime.NewFuture(
			func(ctx Context) (platforms.Event, error) {
				dur := timeout(ctx)
				expire := dur.Milliseconds() + ctx.MillisNow()
				key := "listen-timeout-" + dur.String() + "-" + ctx.GenKey()

				return platforms.TimerEvent{
					Id: key, Expire: uint64(expire),
				}, nil
			},
			func(ctx Context, notify platforms.EventNotify) error {
				_, ok := notify.(platforms.TimerEventNotify)
				if !ok {
					return errors.New(
						"invalid event notify type for TimerEvent",
					)
				}

				timedOut := "timeout"
				ret(ctx, nil, nil, &timedOut)
				return nil
			},
		),
	)
}

//deepslate:block HttpRequestImpl
func HttpRequest(
	method, url string,
	headers map[string]string,
	data []byte,
) ([]byte, error) {
	panic("this is a stub function only to be used in .ds.go files")
}

func HttpRequestImpl(
	line int,
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, *string),
) runtime.AwaitBlock {
	return runtime.Await(
		line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.HttpRequestEvent{
				Method:  method(ctx),
				Url:     url(ctx),
				Headers: headers(ctx),
				Data:    data(ctx),
			}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			httpNotify, ok := notify.(platforms.HttpListenEventNotify)
			if !ok {
				return errors.New(
					"invalid event notify type for HttpRequestEvent",
				)
			}

			if httpNotify.Err != "" {
				ret(ctx, nil, &httpNotify.Err)
				return nil
			}

			ret(ctx, httpNotify.Response, nil)
			return nil
		},
	)
}

//deepslate:block SleepImpl
func Sleep(d time.Duration) {
	panic("this is a stub function only to be used in .ds.go files")
}

func SleepImpl(
	line int,
	duration func(Context) time.Duration,
) runtime.AwaitBlock {
	return runtime.Await(
		line,
		func(ctx Context) (platforms.Event, error) {
			dur := duration(ctx)
			expire := dur.Milliseconds() + ctx.MillisNow()
			key := "timer-" + dur.String() + "-" + ctx.GenKey()

			return platforms.TimerEvent{
				Id: key, Expire: uint64(expire),
			}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			_, ok := notify.(platforms.TimerEventNotify)
			if !ok {
				return errors.New(
					"invalid event notify type for TimerEvent",
				)
			}

			return nil
		},
	)
}

//deepslate:block JsonMarshalImpl
func JsonMarshal(v any) ([]byte, error) {
	panic("this is a stub function only to be used in .ds.go files")
}

func JsonMarshalImpl(
	line int,
	value func(Context) any,
	ret func(Context, []byte, *string),
) runtime.SyncBlock {
	return runtime.Sync(line, func(ctx Context) {
		v := value(ctx)
		bytes, err := json.Marshal(v)

		var errPtr *string
		if err != nil {
			errMsg := err.Error()
			errPtr = &errMsg
		}

		ret(ctx, bytes, errPtr)
	})
}

//deepslate:block JsonUnmarshalImpl
func JsonUnmarshal[T any](data []byte) (T, error) {
	panic("this is a stub function only to be used in .ds.go files")
}

func JsonUnmarshalImpl[T any](
	line int,
	data func(Context) []byte,
	ret func(Context, T, *string),
) runtime.SyncBlock {
	return runtime.Sync(line, func(ctx Context) {
		bytes := data(ctx)
		var result T
		err := json.Unmarshal(bytes, &result)

		var errPtr *string
		if err != nil {
			errMsg := err.Error()
			errPtr = &errMsg
		}

		ret(ctx, result, errPtr)
	})
}
