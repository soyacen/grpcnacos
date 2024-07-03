package esx

import (
	"context"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/soyacen/gox/conc/lazyload"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"esx",
	fx.Provide(NewClients),
	fx.Invoke(
		func(lc fx.Lifecycle, g *lazyload.Group[*elasticsearch.Client]) {
			lc.Append(fx.StopHook(func(ctx context.Context) error {
				return g.Close(ctx)
			}))
		},
	),
)
