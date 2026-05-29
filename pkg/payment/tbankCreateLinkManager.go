package payment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"github.com/skakunma/FishermanTrail/pkg/clients/tbank"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/spf13/viper"
)

type TBankService interface {
	InitPayment(ctx context.Context, req tbank.InitPaymentRequest) (tbank.InitSuccessResponse, error)
}

type TbankCreateLinkManager struct {
	TerminalKey     string
	Password        string
	NotificationURL string
	tbankService    TBankService
}

func NewTbankCreateLinkManager(tbankService TBankService, terminalKey, password, notificationURL string) *TbankCreateLinkManager {
	return &TbankCreateLinkManager{
		TerminalKey:     terminalKey,
		Password:        password,
		NotificationURL: notificationURL,
		tbankService:    tbankService,
	}
}

func DefaultTbankCreateLinkManager() *TbankCreateLinkManager {
	service := tbank.NewService()
	return NewTbankCreateLinkManager(service, viper.GetString("services.TBank.terminalKey"), viper.GetString("services.TBank.password"), viper.GetString("services.TBank.webHookUrl"))
}

func (t *TbankCreateLinkManager) CreateLink(ctx context.Context, payment *paymentModels.Payment) (string, error) {
	req := tbank.InitPaymentRequest{
		TerminalKey:     t.TerminalKey,
		Amount:          int(payment.Amount),
		OrderId:         payment.OrderID.String(),
		NotificationURL: t.NotificationURL,
		Description:     "Оплата заказа Тропа рыбака",
	}

	req.Token = t.createToken(ctx, req.MakeToMap())
	resp, err := t.tbankService.InitPayment(ctx, req)
	if err != nil {
		return "", err
	}

	payment.TBankPaymentId = resp.PaymentId
	return resp.PaymentURL, nil
}

func (t *TbankCreateLinkManager) createToken(ctx context.Context, payload map[string]string) string {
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
