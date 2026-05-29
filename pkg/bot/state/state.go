package state

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/skakunma/FishermanTrail/pkg/logger"
)

type BotStep int

const (
	StepIdle           BotStep = iota // 0
	StepWaitingPhone                  // 1
	StepWaitingPayment                // 2
	StepPaid                          // 3
	StepLost                          // 4
)

type UserState struct {
	Step          BotStep
	LeadID        int64
	PaymentLink   string
	OrderID       string
	LinkSentAt    time.Time
	PaidAt        *time.Time
	RemindersSent int
}

type StateManager struct {
	mu sync.Map
	db *sql.DB
}

func New(db *sql.DB) *StateManager {
	return &StateManager{db: db}
}

func (m *StateManager) Set(telegramID int64, state UserState) {
	m.mu.Store(telegramID, state)

	if m.db == nil {
		return
	}

	var paidAt interface{}
	if state.PaidAt != nil {
		paidAt = *state.PaidAt
	}

	var linkSentAt interface{}
	if !state.LinkSentAt.IsZero() {
		linkSentAt = state.LinkSentAt
	}

	_, err := m.db.Exec(`
		INSERT INTO bot_states (telegram_id, step, lead_id, order_id, payment_link, link_sent_at, paid_at, reminders_sent, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (telegram_id) DO UPDATE SET
			step           = EXCLUDED.step,
			lead_id        = EXCLUDED.lead_id,
			order_id       = EXCLUDED.order_id,
			payment_link   = EXCLUDED.payment_link,
			link_sent_at   = EXCLUDED.link_sent_at,
			paid_at        = EXCLUDED.paid_at,
			reminders_sent = EXCLUDED.reminders_sent,
			updated_at     = NOW()
	`, telegramID, int(state.Step), state.LeadID, state.OrderID, state.PaymentLink, linkSentAt, paidAt, state.RemindersSent)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("state.Set: upsert telegram_id=%d: %v", telegramID, err)
		}
	}
}

func (m *StateManager) Get(telegramID int64) (UserState, bool) {
	v, ok := m.mu.Load(telegramID)
	if !ok {
		return UserState{}, false
	}
	return v.(UserState), true
}

func (m *StateManager) Delete(telegramID int64) {
	m.mu.Delete(telegramID)

	if m.db == nil {
		return
	}

	_, err := m.db.Exec(`DELETE FROM bot_states WHERE telegram_id = $1`, telegramID)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("state.Delete: telegram_id=%d: %v", telegramID, err)
		}
	}
}

func (m *StateManager) GetAll() map[int64]UserState {
	result := make(map[int64]UserState)
	m.mu.Range(func(key, value interface{}) bool {
		result[key.(int64)] = value.(UserState)
		return true
	})
	return result
}

func (m *StateManager) LoadFromDB() error {
	if m.db == nil {
		return fmt.Errorf("db is nil")
	}

	rows, err := m.db.Query(`
		SELECT telegram_id, step, lead_id, order_id, payment_link, link_sent_at, paid_at, reminders_sent
		FROM bot_states
	`)
	if err != nil {
		return fmt.Errorf("LoadFromDB query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			telegramID    int64
			step          int
			leadID        sql.NullInt64
			orderID       sql.NullString
			paymentLink   sql.NullString
			linkSentAt    sql.NullTime
			paidAt        sql.NullTime
			remindersSent int
		)

		if err := rows.Scan(&telegramID, &step, &leadID, &orderID, &paymentLink, &linkSentAt, &paidAt, &remindersSent); err != nil {
			return fmt.Errorf("LoadFromDB scan: %w", err)
		}

		s := UserState{
			Step:          BotStep(step),
			LeadID:        leadID.Int64,
			OrderID:       orderID.String,
			PaymentLink:   paymentLink.String,
			RemindersSent: remindersSent,
		}

		if linkSentAt.Valid {
			s.LinkSentAt = linkSentAt.Time
		}

		if paidAt.Valid {
			t := paidAt.Time
			s.PaidAt = &t
		}

		m.mu.Store(telegramID, s)
	}

	return rows.Err()
}
