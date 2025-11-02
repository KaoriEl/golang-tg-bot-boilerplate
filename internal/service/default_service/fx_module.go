package default_service

import (
	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		NewDefaultService,
	),
)
