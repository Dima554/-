package user

import (
	"github.com/skakunma/FishermanTrail/pkg/api/user"
	"github.com/skakunma/FishermanTrail/pkg/http/config"
)

func StartApplication() error {
	const serviceName = "user"

	app := config.NewApp(serviceName)

	app.Init()
	user.LoadAllApi(app)

	c := app.Start()

	_ = <-c

	return app.Shutdown()
}
