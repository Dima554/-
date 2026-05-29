package config

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	cutomViper "github.com/skakunma/FishermanTrail/pkg/http/viper"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	"github.com/spf13/viper"
)

type App struct {
	*fiber.App
	ServiceName string
}

func (app *App) StopApp() {
	_ = app.Shutdown()
}

func (app *App) Init() {
	logger.InitLogger()

	cutomViper.LoadViper(app.ServiceName)

	// Metrics middleware

	app.Use(middleware.CORSMiddleware())
	// Metrics handler
}

func (app *App) Start() chan os.Signal {
	httpListen := viper.GetString("app.http")
	httpsListen := viper.GetString("app.https")

	go func() {
		err := app.Listen(httpListen)
		if err != nil {
			panic(err)
		}
	}()

	go func() {
		certFile := viper.GetString("app.cert")
		keyFile := viper.GetString("app.certKey")
		if certFile != "" && keyFile != "" {
			err := app.ListenTLS(httpsListen, certFile, keyFile)
			if err != nil {
				panic(err)
			}
		}
	}()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	return c

}

func NewApp(serviceName string) *App {
	return &App{App: fiber.New(), ServiceName: serviceName}
}
