package flows

import (
	ds "github.com/RainingComputers/deepslate/pkg"
)

func Counter() ds.ProgramBlock {
	return ds.Program(ds.Body(
		ds.Sync(func(ctx ds.Context) { ctx.SetVar("evenCount", (0)) }),
		ds.Sync(func(ctx ds.Context) { ctx.SetVar("oddCount", (0)) }),
		ds.BodyLabeled(
			"__label_24__",
			ds.HttpListen(
				func(ctx ds.Context) string { return "POST" },
				func(ctx ds.Context) string { return "/numbers" },
				func(ctx ds.Context, value0 []byte, value1 *string) {
					ctx.SetVar("__return_30_0__", (value0))
					ctx.SetVar("__return_30_1__", (value1))
				},
				13,
			),
			ds.Sync(
				func(ctx ds.Context) { ctx.SetVar("requestData", (ds.GetVar[[]byte](ctx, "__return_30_0__"))) },
			),
			ds.Sync(
				func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__return_30_1__"))) },
			),
			ds.If(
				func(ctx ds.Context) bool { return ((ds.GetError(ctx, "err")) != ((*string)(nil))) },
				ds.Body(
					ds.Ret(
						func(ctx ds.Context) { ctx.SetVar("__return__", (ds.GetError(ctx, "err"))) },
					),
				),
				ds.Body(ds.Pass()),
			),
			ds.JsonUnmarshal[[]int](
				func(ctx ds.Context) []byte { return ds.GetVar[[]byte](ctx, "requestData") },
				func(ctx ds.Context, value0 []int, value1 *string) {
					ctx.SetVar("__return_52_0__", (value0))
					ctx.SetVar("__return_52_1__", (value1))
				},
			),
			ds.Sync(
				func(ctx ds.Context) { ctx.SetVar("numbers", (ds.GetVar[[]int](ctx, "__return_52_0__"))) },
			),
			ds.Sync(
				func(ctx ds.Context) { ctx.SetVar("err", (ds.GetError(ctx, "__return_52_1__"))) },
			),
			ds.If(
				func(ctx ds.Context) bool { return ((ds.GetError(ctx, "err")) != ((*string)(nil))) },
				ds.Body(
					ds.Ret(
						func(ctx ds.Context) { ctx.SetVar("__return__", (ds.GetError(ctx, "err"))) },
					),
				),
				ds.Body(ds.Pass()),
			),
			ds.Body(
				ds.Sync(func(ctx ds.Context) { ctx.SetVar("_", (0)) }),
				ds.BodyLabeled(
					"__label_69__",
					ds.If(
						func(ctx ds.Context) bool { return (ds.GetVar[int](ctx, "_") < len(ds.GetVar[[]int](ctx, "numbers"))) },
						ds.Body(
							ds.Sync(
								func(ctx ds.Context) { ctx.SetVar("num", (ds.GetVar[[]int](ctx, "numbers")[ds.GetVar[int](ctx, "_")])) },
							),
							ds.If(
								func(ctx ds.Context) bool { return (((ds.GetVar[int](ctx, "num")) % (2)) == (0)) },
								ds.Body(
									ds.Sync(
										func(ctx ds.Context) { ctx.SetVar("evenCount", ((ds.GetVar[int](ctx, "evenCount")) + (1))) },
									),
								),
								ds.Body(
									ds.Sync(
										func(ctx ds.Context) { ctx.SetVar("oddCount", ((ds.GetVar[int](ctx, "oddCount")) + (1))) },
									),
								),
							),
							ds.Sync(
								func(ctx ds.Context) { ctx.SetVar("_", (ds.GetVar[int](ctx, "_") + 1)) },
							),
							ds.Goto("__label_69__"),
						),
						ds.Body(ds.Pass()),
					),
				),
			),
			ds.Goto("__label_24__"),
		),
	), "//go:generate dpslc $GOFILE\n\npackage flows\n\n//lint:ignore ST1001 dot import required for deepslate\nimport . \"github.com/RainingComputers/deepslate/prelude\"\n\nfunc CounterSpec() error {\n\tvar evenCount int = 0\n\tvar oddCount int = 0\n\n\tfor {\n\t\trequestData, err := HttpListen(\"POST\", \"/numbers\")\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\n\t\tnumbers, err := JsonUnmarshal[[]int](requestData)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\n\t\tfor _, num := range numbers {\n\t\t\tif num%2 == 0 {\n\t\t\t\tevenCount = evenCount + 1\n\t\t\t} else {\n\t\t\t\toddCount = oddCount + 1\n\t\t\t}\n\t\t}\n\n\t}\n}\n")
}
