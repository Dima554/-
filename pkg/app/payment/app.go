package payment

import (
	"context"

	"github.com/skakunma/FishermanTrail/pkg/api/payment"
	"github.com/skakunma/FishermanTrail/pkg/http/config"
	paymentPkg "github.com/skakunma/FishermanTrail/pkg/payment"
)

func StartApplication() error {
	const serviceName = "payment"

	app := config.NewApp(serviceName)

	app.Init()
	payment.LoadAllApi(app)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go paymentPkg.DefaultPaymentExpiryScheduler().Run(ctx)

	c := app.Start()

	_ = <-c

	return app.Shutdown()
}
