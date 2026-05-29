package payment

import (
	"context"
	"net/http"
	"time"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	"github.com/skakunma/FishermanTrail/pkg/clients/tbank"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
	"github.com/spf13/viper"
)

const (
	paymentExpiryDuration = 30 * time.Minute
	schedulerInterval     = time.Second * 30
)

var pendingStatuses = "'" +
	string(paymentModels.PaymentStatusNew) + "','" +
	string(paymentModels.PaymentStatusFormShowed) + "','" +
	string(paymentModels.PaymentStatusAuthorized) + "'"

type PaymentExpiryScheduler struct {
	paymentManager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment]
	tbankSvc       *tbank.Service
	terminalKey    string
	password       string
}

func NewPaymentExpiryScheduler(
	paymentManager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment],
	tbankSvc *tbank.Service,
	terminalKey, password string,
) *PaymentExpiryScheduler {
	return &PaymentExpiryScheduler{
		paymentManager: paymentManager,
		tbankSvc:       tbankSvc,
		terminalKey:    terminalKey,
		password:       password,
	}
}

func DefaultPaymentExpiryScheduler() *PaymentExpiryScheduler {
	return NewPaymentExpiryScheduler(
		baseUniversalManager.NewUniversalManager[types.UUID, *paymentModels.Payment](
			store.GetMasterDB(), store.GetSlaveDB(), paymentModels.PaymentTable, nil,
		),
		tbank.NewService(),
		viper.GetString("services.TBank.terminalKey"),
		viper.GetString("services.TBank.password"),
	)
}

func (s *PaymentExpiryScheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(schedulerInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processExpired(ctx)
		}
	}
}

func (s *PaymentExpiryScheduler) processExpired(ctx context.Context) {
	deadline := time.Now().Add(-paymentExpiryDuration)

	payments, err := s.paymentManager.GetRecordsWithTail(ctx,
		"WHERE status IN ("+pendingStatuses+")")
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("PaymentExpiryScheduler: query expired payments: %v", err)
		}
		return
	}

	for _, p := range payments {
		if p.CreatedAt.Before(deadline) {
			s.handleExpiredPayment(ctx, p)
		}
		// non-expired: wait for TBank webhook
	}
}

func (s *PaymentExpiryScheduler) handleExpiredPayment(ctx context.Context, p *paymentModels.Payment) {
	if p.TBankPaymentId == "" {
		// No TBank PaymentId — just mark canceled locally
		s.updateStatus(ctx, p.ID, paymentModels.PaymentStatusCanceled)
		return
	}

	if p.Status == paymentModels.PaymentStatusConfirmed {
		return
	}

	state, err := s.tbankSvc.GetPaymentState(ctx, s.terminalKey, s.password, p.TBankPaymentId)
	if err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("PaymentExpiryScheduler: GetPaymentState %s: %v", p.ID, err)
		}
		return
	}

	if paymentModels.PaymentStatus(state.Status) == paymentModels.PaymentStatusConfirmed {
		// Re-read from DB to avoid double-confirm race with the TBank webhook.
		fresh, dbErr := s.paymentManager.GetRecordsWithTail(ctx, "WHERE id = $1", p.ID)
		if dbErr == nil && len(fresh) > 0 && fresh[0].Status == paymentModels.PaymentStatusConfirmed {
			return // webhook already processed this payment
		}
		s.updateStatus(ctx, p.ID, paymentModels.PaymentStatusConfirmed)
		s.confirmOrder(ctx, p.OrderID.String())
		return
	}

	// Not paid — cancel in TBank and mark canceled locally
	if err := s.tbankSvc.CancelPayment(ctx, s.terminalKey, s.password, p.TBankPaymentId); err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("PaymentExpiryScheduler: CancelPayment %s: %v", p.ID, err)
		}
	}
	s.updateStatus(ctx, p.ID, paymentModels.PaymentStatusCanceled)
}

func (s *PaymentExpiryScheduler) confirmOrder(ctx context.Context, orderID string) {
	orderClient := clients.NewBaseClient("order")
	if err := orderClient.WithContext(ctx).DoRequest(
		"/v1/order/internal/confirm",
		http.MethodPost,
		map[string]string{"order_id": orderID},
		nil,
	); err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("PaymentExpiryScheduler: confirmOrder %s: %v", orderID, err)
		}
	}
}

func (s *PaymentExpiryScheduler) updateStatus(ctx context.Context, id types.UUID, status paymentModels.PaymentStatus) {
	if err := s.paymentManager.UpdateRecords(ctx, "status", string(status), []types.UUID{id}); err != nil {
		if logger.Logger != nil {
			logger.Logger.Errorf("PaymentExpiryScheduler: UpdateRecords %s: %v", id, err)
		}
	}
}
