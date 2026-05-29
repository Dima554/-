package clients

import (
	"context"
	"fmt"
	"net/http"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/models/order"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

type OrderClient struct {
	client *clients.Client
}

func NewOrderClient() *OrderClient {
	return &OrderClient{client: clients.NewBaseClient("order")}
}

type createOrderResponse struct {
	PaymentLink string `json:"payment_link"`
}

// CreateSubscriptionOrder creates an order for the given subscription product ID
// and returns the payment link.
func (c *OrderClient) CreateSubscriptionOrder(ctx context.Context, subscriptionID string, userId types.UUID) (string, error) {
	payload := []order.ProductQuantity{
		{Id: subscriptionID, Quantity: 1, ProductType: order.ProductTypeSubscription},
	}

	var resp helpersHttp.BaseResponse[string]
	err := c.client.WithContext(ctx).DoRequest(fmt.Sprintf("/v1/order?userId=%s", userId.String()), http.MethodPost, payload, &resp)
	if err != nil {
		return "", fmt.Errorf("orderClient.CreateSubscriptionOrder: %w", err)
	}

	return resp.Data, nil
}
