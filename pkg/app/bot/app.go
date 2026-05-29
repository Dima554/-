package bot

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	botPkg "github.com/skakunma/FishermanTrail/pkg/bot"
	"github.com/skakunma/FishermanTrail/pkg/bot/handlers"
	amoCRM "github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	customViper "github.com/skakunma/FishermanTrail/pkg/http/viper"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/skakunma/FishermanTrail/pkg/middleware"
	"github.com/spf13/viper"
)

// StartApplication initialises and runs the bot microservice.
func StartApplication() error {
	// 1. Init viper with "bot" config name
	customViper.LoadViper("bot")

	// 2. Init zerolog logger
	logger.InitLogger()

	// 3. Connect to DB (master DSN)
	dsn := viper.GetString("db.master.dsn")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("db open: %w", err)
	}
	if err := db.Ping(); err != nil {
		return fmt.Errorf("db ping: %w", err)
	}

	// 4. Run migrations
	if err := runMigrations(db); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	// 5. Create Bot instance
	b, err := botPkg.New(db)
	if err != nil {
		return fmt.Errorf("bot.New: %w", err)
	}

	// 6. Load state from DB
	if err := b.GetState().LoadFromDB(); err != nil {
		logger.Logger.Errorf("LoadFromDB: %v", err)
	}

	ctx := context.Background()

	// 7. Load amoCRM pipeline statuses
	if pipelineID := viper.GetInt("services.amo_crm.pipeline_id"); pipelineID != 0 {
		if err := amoCRM.NewService().LoadPipelineStatuses(ctx, pipelineID); err != nil {
			logger.Logger.Errorf("LoadPipelineStatuses: %v", err)
		}
	}

	// 8. Start scheduler in goroutine
	go b.GetScheduler().Run(ctx)

	// 9. Start Fiber internal server
	fiberApp := fiber.New()
	fiberApp.Post("/internal/subscription/activate",
		middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{OnlyInternal: true}),
		handlers.ActivateHandler(b.GetAPI(), b.GetState(), b.GetUserClient(), b.GetAmoCRM()),
	)
	fiberApp.Post("/internal/push",
		middleware.JWTAuthMiddleware(middleware.JWTMiddlewareConfig{OnlyInternal: true}),
		handlers.PushHandler(b.GetAPI(), b.GetUserClient()),
	)

	httpAddr := viper.GetString("app.http")
	go func() {
		if err := fiberApp.Listen(httpAddr); err != nil {
			logger.Logger.Errorf("fiber listen: %v", err)
		}
	}()

	// 10. Run bot long polling (blocking)
	return b.Run(ctx)
}

func runMigrations(db *sql.DB) error {
	data, err := os.ReadFile("migrations/bot.sql")
	if err != nil {
		return fmt.Errorf("read migration: %w", err)
	}
	_, err = db.Exec(string(data))
	return err
}
