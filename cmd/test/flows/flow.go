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
				0,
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
	), "")
}
