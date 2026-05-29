package payment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
	"github.com/spf13/viper"
)

type WebhookTBankPaymentRequest struct {
	TerminalKey string                      `json:"TerminalKey" binding:"required"`
	OrderId     string                      `json:"OrderId" binding:"required"`
	Success     bool                        `json:"Success"`
	Status      paymentModels.PaymentStatus `json:"Status"`
	PaymentId   int64                       `json:"PaymentId"`
	ErrorCode   string                      `json:"ErrorCode"`
	Amount      int64                       `json:"Amount" binding:"required"`
	CardId      int64                       `json:"CardId"`
	Pan         string                      `json:"Pan"`
	ExpDate     string                      `json:"ExpDate"`
	Token       string                      `json:"Token" binding:"required"`
}

func (w WebhookTBankPaymentRequest) MakeToMap() map[string]string {
	return map[string]string{
		"TerminalKey": w.TerminalKey,
		"OrderId":     w.OrderId,
		"Success":     strconv.FormatBool(w.Success),
		"Status":      string(w.Status),
		"PaymentId":   strconv.FormatInt(w.PaymentId, 10),
		"ErrorCode":   w.ErrorCode,
		"Amount":      strconv.FormatInt(w.Amount, 10),
		"CardId":      strconv.FormatInt(w.CardId, 10),
		"Pan":         w.Pan,
		"ExpDate":     w.ExpDate,
	}
}

var ErrForbidden = errors.New("forbidden")

type TBankWebhookManager struct {
	Password          string
	paymentLogManager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.PaymentLog]
	paymentManager    baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment]
}

func NewTBankWebhookManager(Password string,
	paymentLogManager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.PaymentLog],
	paymentManager baseUniversalManager.UniversalManagerInterface[types.UUID, *paymentModels.Payment],
) *TBankWebhookManager {
	return &TBankWebhookManager{
		Password:          Password,
		paymentLogManager: paymentLogManager,
		paymentManager:    paymentManager,
	}
}

func DefaultTBankWebhookManager() *TBankWebhookManager {
	return NewTBankWebhookManager(
		viper.GetString("services.TBank.password"),
		baseUniversalManager.NewUniversalManager[types.UUID, *paymentModels.PaymentLog](store.GetMasterDB(), store.GetSlaveDB(), paymentModels.PaymentLogTable, nil),
		baseUniversalManager.NewUniversalManager[types.UUID, *paymentModels.Payment](store.GetMasterDB(), store.GetSlaveDB(), paymentModels.PaymentTable, nil),
	)
}

func (t *TBankWebhookManager) Handle(ctx context.Context, req WebhookTBankPaymentRequest) error {
	token := t.createToken(ctx, req.MakeToMap())

	if token != req.Token {
		return ErrForbidden
	}

	metadata, err := json.Marshal(req)
	if err != nil {
		return errors.New("invalid metadata")
	}

	var JsonMetaData = make(types.JSONStringMap)

	_ = json.Unmarshal(metadata, &JsonMetaData)

	err = t.paymentLogManager.CreateRecordsRetrieve(ctx, &paymentModels.PaymentLog{
		ID:        types.RandomUUIDV7(),
		PaymentID: types.ParseUUID(req.OrderId),
		Metadata:  JsonMetaData,
		CreatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("failed to create payment log: %w", err)
	}

	var payment paymentModels.Payment

	records, err := t.paymentManager.GetRecordsWithTail(ctx, "WHERE order_id = $1", types.ParseUUID(req.OrderId))
	if err != nil {
		return fmt.Errorf("failed to get payment: %w", err)
	}

	if records == nil || len(records) == 0 {
		return fmt.Errorf("payment not found")
	}

	payment = *records[0]

	if int64(payment.Amount) != req.Amount {
		return fmt.Errorf("invalid amount: %d != %d", payment.Amount, req.Amount)
	}

	alreadyConfirmed := payment.Status == paymentModels.PaymentStatusConfirmed

	// Don't downgrade: if payment is already CONFIRMED, ignore any earlier-status webhook arriving late.
	if alreadyConfirmed && req.Status != paymentModels.PaymentStatusConfirmed {
		return nil
	}

	err = t.paymentManager.UpdateRecords(ctx, "status", string(req.Status), []types.UUID{payment.ID})
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	if req.Status == paymentModels.PaymentStatusConfirmed && !alreadyConfirmed {
		orderClient := clients.NewBaseClient("order")
		err = orderClient.WithContext(ctx).DoRequest(
			"/v1/order/internal/confirm",
			http.MethodPost,
			map[string]string{"order_id": req.OrderId},
			nil,
		)
		if err != nil {
			return fmt.Errorf("failed to confirm order: %w", err)
		}
	}

	return nil
}

func (t *TBankWebhookManager) createToken(ctx context.Context, payload map[string]string) string {
	payload["Password"] = t.Password

	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	builder := strings.Builder{}
	for _, key := range keys {
		builder.WriteString(payload[key])
	}

	sign := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sign[:])
}
