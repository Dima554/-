package scheduler

import (
	"context"
	"database/sql"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/skakunma/FishermanTrail/pkg/bot/state"
	amoCRM "github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	"github.com/skakunma/FishermanTrail/pkg/logger"
)

// Scheduler runs periodic reminder checks for users in StepWaitingPayment.
type Scheduler struct {
	db     *sql.DB
	api    *tgbotapi.BotAPI
	sm     *state.StateManager
	amoCli *amoCRM.Service
}

// New creates a new Scheduler.
func New(db *sql.DB, api *tgbotapi.BotAPI, sm *state.StateManager, amoCli *amoCRM.Service) *Scheduler {
	return &Scheduler{
		db:     db,
		api:    api,
		sm:     sm,
		amoCli: amoCli,
	}
}

// Run starts the reminder loop. Should be called in a goroutine.
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick()
		}
	}
}

func (s *Scheduler) tick() {
	rows, err := s.db.Query(`
		SELECT telegram_id, lead_id, payment_link, link_sent_at, reminders_sent
		FROM bot_states
		WHERE step = $1
	`, int(state.StepWaitingPayment))
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("scheduler.tick: query: %v", err)
		}
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			telegramID    int64
			leadID        sql.NullInt64
			paymentLink   sql.NullString
			linkSentAt    sql.NullTime
			remindersSent int
		)

		if err := rows.Scan(&telegramID, &leadID, &paymentLink, &linkSentAt, &remindersSent); err != nil {
			if logger.Logger != nil {
				logger.Logger.Errorf("scheduler.tick: scan: %v", err)
			}
			continue
		}

		if !linkSentAt.Valid {
			continue
		}

		diff := time.Since(linkSentAt.Time)
		link := paymentLink.String
		lID := leadID.Int64

		switch {
		case diff > 168*time.Hour && remindersSent >= 3:
			// Mark as lost
			s.updateStep(telegramID, state.StepLost, remindersSent)
			if lID != 0 {
				go func(id int64) {
					if err := s.amoCli.UpdateLeadStatus(context.Background(), id, amoCRM.AmoStatusLost); err != nil {
						if logger.Logger != nil {
							logger.Logger.Warn().Msgf("scheduler: amoCRM.UpdateLeadStatus Lost: %v", err)
						}
					}
				}(lID)
			}

		case diff > 72*time.Hour && remindersSent == 2:
			s.sendReminder(telegramID, link, 3,
				"Последний доступ. Мы периодически закрываем вход в клуб. Если планировали — лучше зайти сейчас.")
			s.updateReminders(telegramID, 3)
			if lID != 0 {
				go func(id int64) {
					if err := s.amoCli.UpdateLeadStatus(context.Background(), id, amoCRM.AmoStatusFollowUp); err != nil {
						if logger.Logger != nil {
							logger.Logger.Warn().Msgf("scheduler: amoCRM.UpdateLeadStatus FollowUp: %v", err)
						}
					}
				}(lID)
			}

		case diff > 24*time.Hour && remindersSent == 1:
			s.sendReminder(telegramID, link, 2,
				"Вы не завершили вход в клуб. Сейчас внутри: отчёты, закрытые предложения и обсуждение снастей.")
			s.updateReminders(telegramID, 2)

		case diff > time.Hour && remindersSent == 0:
			s.sendReminder(telegramID, link, 1,
				"Напоминаю: доступ в клуб открыт. Многие участники окупают подписку уже первой покупкой снастей.")
			s.updateReminders(telegramID, 1)
			if lID != 0 {
				go func(id int64) {
					if err := s.amoCli.UpdateLeadStatus(context.Background(), id, amoCRM.AmoStatusWaiting); err != nil {
						if logger.Logger != nil {
							logger.Logger.Warn().Msgf("scheduler: amoCRM.UpdateLeadStatus Waiting: %v", err)
						}
					}
				}(lID)
			}
		}
	}
}

func (s *Scheduler) sendReminder(telegramID int64, paymentLink string, _ int, text string) {
	msg := tgbotapi.NewMessage(telegramID, text)
	msg.ParseMode = "Markdown"
	if _, err := s.api.Send(msg); err != nil {
		if logger.Logger != nil {
			logger.Logger.Warn().Msgf("scheduler.sendReminder telegram_id=%d: %v", telegramID, err)
		}
	}
}

func (s *Scheduler) updateReminders(telegramID int64, count int) {
	_, err := s.db.Exec(`
		UPDATE bot_states SET reminders_sent = $1, updated_at = NOW() WHERE telegram_id = $2
	`, count, telegramID)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("scheduler.updateReminders telegram_id=%d: %v", telegramID, err)
		}
	}

	// Sync memory
	if st, ok := s.sm.Get(telegramID); ok {
		st.RemindersSent = count
		s.sm.Set(telegramID, st)
	}
}

func (s *Scheduler) updateStep(telegramID int64, step state.BotStep, remindersSent int) {
	_, err := s.db.Exec(`
		UPDATE bot_states SET step = $1, updated_at = NOW() WHERE telegram_id = $2
	`, int(step), telegramID)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("scheduler.updateStep telegram_id=%d: %v", telegramID, err)
		}
	}

	// Sync memory
	if st, ok := s.sm.Get(telegramID); ok {
		st.Step = step
		st.RemindersSent = remindersSent
		s.sm.Set(telegramID, st)
	}
}
