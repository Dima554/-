package payment

import (
	"context"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	"github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

type Service struct {
	client *clients.Client
}

func NewService() *Service {
	client := clients.NewBaseClient("payment")
	return &Service{client: client}
}

func (s *Service) RetrievePaymentLink(ctx context.Context, orderId types.UUID, userId types.UUID, amount float64, paymentMethodId payment.PaymentMethodId) (string, error) {
	var req = payment.Payment{
		Amount:          amount,
		UserID:          userId,
		OrderID:         orderId,
		PaymentMethodID: paymentMethodId,
	}

	var resp http.BaseResponse[string]
	err := s.client.WithContext(ctx).DoRequest("/v1/payment/internal/init", "POST", req, &resp)
	if err != nil {
		return "", err
	}

	return resp.Data, nil
}
