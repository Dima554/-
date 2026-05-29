package bot

import (
	"context"
	"crypto/tls"
	"database/sql"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/bot/handlers"
	"github.com/skakunma/FishermanTrail/pkg/bot/scheduler"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	amoCRM "github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	"github.com/spf13/viper"
)

// Bot is the main Telegram bot struct.
type Bot struct {
	api       *tgbotapi.BotAPI
	state     *state.StateManager
	scheduler *scheduler.Scheduler
	userCli   *botClients.UserClient
	orderCli  *botClients.OrderClient
	amoCli    *amoCRM.Service
	db        *sql.DB
}

// New creates and initialises a new Bot instance.
func New(db *sql.DB) (*Bot, error) {
	token := viper.GetString("services.telegram.bot_token")

	// Force HTTP/1.1 to prevent tinyproxy deadlock caused by HTTP/2 multiplexing
	// getUpdates (long-poll) and sendMessage on a single CONNECT tunnel.
	http11Client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{},
			TLSNextProto: make(map[string]func(authority string, c *tls.Conn) http.RoundTripper),
		},
	}
	api, err := tgbotapi.NewBotAPIWithClient(token, tgbotapi.APIEndpoint, http11Client)
	if err != nil {
		return nil, err
	}

	sm := state.New(db)
	userCli := botClients.NewUserClient()
	orderCli := botClients.NewOrderClient()
	amoCli := amoCRM.NewService()

	sched := scheduler.New(db, api, sm, amoCli)

	return &Bot{
		api:       api,
		state:     sm,
		scheduler: sched,
		userCli:   userCli,
		orderCli:  orderCli,
		amoCli:    amoCli,
		db:        db,
	}, nil
}

// GetAPI exposes the BotAPI for the Fiber handlers.
func (b *Bot) GetAPI() *tgbotapi.BotAPI {
	return b.api
}

// GetState exposes the StateManager.
func (b *Bot) GetState() *state.StateManager {
	return b.state
}

// GetUserClient exposes the UserClient.
func (b *Bot) GetUserClient() *botClients.UserClient {
	return b.userCli
}

// GetAmoCRM exposes the AmoCRM service.
func (b *Bot) GetAmoCRM() *amoCRM.Service {
	return b.amoCli
}

// GetScheduler exposes the Scheduler.
func (b *Bot) GetScheduler() *scheduler.Scheduler {
	return b.scheduler
}

// Run starts the long-polling loop. Blocks until ctx is cancelled.
func (b *Bot) Run(ctx context.Context) error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	if logger.Logger != nil {
		logger.Logger.Infof("Bot started as @%s", b.api.Self.UserName)
	}

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return ctx.Err()
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			b.dispatch(update)
		}
	}
}

func (b *Bot) dispatch(update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		if logger.Logger != nil {
			logger.Logger.Infof("dispatch: callback from %d data=%s", update.CallbackQuery.From.ID, update.CallbackQuery.Data)
		}
		handlers.HandleCallback(b.api, update, b.state, b.userCli, b.orderCli)
		return
	}

	if update.Message == nil {
		return
	}

	if logger.Logger != nil {
		logger.Logger.Infof("dispatch: message from %d text=%q contact=%v", update.Message.From.ID, update.Message.Text, update.Message.Contact != nil)
	}

	if update.Message.Contact != nil {
		handlers.HandleContact(b.api, update, b.state, b.userCli, b.orderCli, b.amoCli)
		return
	}

	if update.Message.IsCommand() && update.Message.Command() == "start" {
		handlers.HandleStart(b.api, update, b.state, b.userCli)
		return
	}

	handlers.HandleUnknown(b.api, update)
}
