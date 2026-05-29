package handlers

import (
	"context"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	"github.com/skakunma/FishermanTrail/pkg/logger"
)

const shopURL = "https://troparybacka.kidok.tech"

// webAppInfo and shopKeyboard allow sending a Mini App button since tgbotapi v5 lacks native WebApp support.
type webAppInfo struct {
	URL string `json:"url"`
}

type webAppButton struct {
	Text   string     `json:"text"`
	WebApp webAppInfo `json:"web_app"`
}

type callbackButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

type mixedKeyboard struct {
	InlineKeyboard [][]interface{} `json:"inline_keyboard"`
}

// HandleStart handles the /start command.
func HandleStart(api *tgbotapi.BotAPI, update tgbotapi.Update, sm *state.StateManager, userCli *botClients.UserClient) {
	chatID := update.Message.Chat.ID
	telegramID := update.Message.From.ID

	if s, ok := sm.Get(telegramID); ok && s.Step == state.StepPaid {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		user, err := userCli.GetUserByTelegramId(ctx, telegramID)
		if err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("HandleStart: GetUserByTelegramId: %v", err)
			}
			// fallback: assume still active
			msg := tgbotapi.NewMessage(chatID, "Вы уже в клубе!")
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = mixedKeyboard{
				InlineKeyboard: [][]interface{}{
					{webAppButton{Text: "🛒 Открыть магазин", WebApp: webAppInfo{URL: shopURL}}},
				},
			}
			_, _ = api.Send(msg)
			return
		}

		sub, err := userCli.GetSubscription(ctx, user.ID)
		if err != nil || sub == nil || sub.ExparationDate.Before(time.Now()) {
			// subscription expired or not found — offer renewal
			msg := tgbotapi.NewMessage(chatID, "⏰ Ваша подписка истекла. Хотите продлить?")
			msg.ParseMode = "Markdown"
			msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
				tgbotapi.NewInlineKeyboardRow(
					tgbotapi.NewInlineKeyboardButtonData("🔄 Продлить подписку", "enter_club"),
				),
			)
			_, _ = api.Send(msg)
			return
		}

		msg := tgbotapi.NewMessage(chatID, "Вы уже в клубе!")
		msg.ParseMode = "Markdown"
		msg.ReplyMarkup = mixedKeyboard{
			InlineKeyboard: [][]interface{}{
				{webAppButton{Text: "🛒 Открыть магазин", WebApp: webAppInfo{URL: shopURL}}},
			},
		}
		_, _ = api.Send(msg)
		return
	}

	offerText := `🎣 *Тропа Рыбака — закрытый клуб рыболовов*

Внутри клуба:
• Закрытые цены на снасти ниже рынка
• Рыболовные отчёты участников
• Обсуждения и советы от опытных рыбаков

Подписка — 3 000 ₽/мес. Первая покупка снастей обычно её окупает.`

	msg := tgbotapi.NewMessage(chatID, offerText)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = mixedKeyboard{
		InlineKeyboard: [][]interface{}{
			{webAppButton{Text: "🛒 Открыть магазин", WebApp: webAppInfo{URL: shopURL}}},
			{callbackButton{Text: "🎣 Войти в клуб", CallbackData: "enter_club"}},
		},
	}
	if _, err := api.Send(msg); err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("HandleStart: api.Send offer: %v", err)
		}
	}
}

func sendPaymentLink(api *tgbotapi.BotAPI, chatID int64, paymentLink string) error {
	if paymentLink == "" {
		msg := tgbotapi.NewMessage(chatID, "❌ Не удалось создать ссылку для оплаты. Попробуйте позже.")
		_, err := api.Send(msg)
		return err
	}

	text := "💳 Оплата подписки\n\nДля завершения регистрации оплатите подписку:"
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("Перейти к оплате →", paymentLink),
		),
	)
	_, err := api.Send(msg)
	return err
}
