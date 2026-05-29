package order

import (
	"github.com/skakunma/FishermanTrail/pkg/api/order"
	"github.com/skakunma/FishermanTrail/pkg/http/config"
)

func StartApplication() error {
	const serviceName = "order"

	app := config.NewApp(serviceName)

	app.Init()

	order.LoadAllApi(app)

	c := app.Start()

	_ = <-c

	return app.Shutdown()
}
