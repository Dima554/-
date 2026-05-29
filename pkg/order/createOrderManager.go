package order

import (
	"context"
	"time"

	"github.com/skakunma/FishermanTrail/pkg/clients/mySklad"
	paymentSerivce "github.com/skakunma/FishermanTrail/pkg/clients/payment"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
	"github.com/skakunma/FishermanTrail/pkg/models/payment"
	paymentModels "github.com/skakunma/FishermanTrail/pkg/models/payment"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type PaymentLinkRetriever interface {
	RetrievePaymentLink(ctx context.Context, orderId types.UUID, userId types.UUID, amount float64, paymentMethodId payment.PaymentMethodId) (string, error)
}

type ProductRetriever interface {
	RetrieveProduct(ctx context.Context, productId string, hasSub bool) (*orderModels.Product, error)
}
type CreateOrderManager struct {
	manager              baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Order]
	orderProductManager  baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.OrderProduct]
	paymentLinkRetriever PaymentLinkRetriever
	productRetriever     ProductRetriever
	subscriptionsManager baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Subscription]
}

func NewCreateOrderManager(manager baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Order], orderProductManager baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.OrderProduct], paymentLinkRetriever PaymentLinkRetriever, productRetriever ProductRetriever, subscriptionsManager baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Subscription]) *CreateOrderManager {
	return &CreateOrderManager{
		manager:              manager,
		orderProductManager:  orderProductManager,
		paymentLinkRetriever: paymentLinkRetriever,
		productRetriever:     productRetriever,
		subscriptionsManager: subscriptionsManager,
	}
}

func DefaultCreateOrderManager() *CreateOrderManager {
	return NewCreateOrderManager(
		baseUniversalManager.NewUniversalManager[types.UUID, *orderModels.Order](store.GetMasterDB(), store.GetSlaveDB(), orderModels.OrderTable, nil),
		baseUniversalManager.NewUniversalManager[types.UUID, *orderModels.OrderProduct](store.GetMasterDB(), store.GetSlaveDB(), orderModels.OrderProductTable, nil),
		paymentSerivce.NewService(),
		mySklad.NewService(),
		baseUniversalManager.NewUniversalManager[types.UUID, *orderModels.Subscription](store.GetMasterDB(), store.GetSlaveDB(), orderModels.SubscriptionTable, nil),
	)
}

func (c *CreateOrderManager) CreateOrder(ctx context.Context, products []orderModels.ProductQuantity, userId types.UUID, hasSub bool) (string, error) {
	order := orderModels.Order{
		ID:        types.RandomUUIDV7(),
		UserID:    userId,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	var orderProducts []*orderModels.OrderProduct
	var sum float64

	for _, productQuantity := range products {
		switch productQuantity.ProductType {
		case orderModels.ProductTypeProduct:
			product, err := c.productRetriever.RetrieveProduct(ctx, productQuantity.Id, hasSub)
			if err != nil {
				return "", err
			}

			orderProducts = append(orderProducts, &orderModels.OrderProduct{
				ID:           types.RandomUUIDV7(),
				OrderId:      order.ID,
				ProductID:    product.ID,
				ProductType:  orderModels.ProductTypeProduct,
				ProductName:  product.Name,
				ProductPrice: product.Cost,
				Quantity:     productQuantity.Quantity,
			})

			sum += float64(productQuantity.Quantity) * product.Cost

		case orderModels.ProductTypeSubscription:
			var sub orderModels.Subscription
			err := c.subscriptionsManager.GetOneRetrieve(ctx, types.ParseUUID(productQuantity.Id), &sub)
			if err != nil {
				return "", err
			}

			orderProducts = append(orderProducts, &orderModels.OrderProduct{
				ID:           types.RandomUUIDV7(),
				OrderId:      order.ID,
				ProductType:  orderModels.ProductTypeSubscription,
				ProductID:    sub.ID.String(),
				ProductName:  "Подписка",
				ProductPrice: float64(sub.Price),
				Quantity:     productQuantity.Quantity,
			})

			sum += float64(sub.Price)
		}

	}

	order.TotalAmount = int64(sum)

	err := c.manager.CreateRetrieve(ctx, &order)
	if err != nil {
		return "", err
	}

	err = c.orderProductManager.CreateRecordsRetrieve(ctx, orderProducts...)
	if err != nil {
		return "", err
	}

	return c.paymentLinkRetriever.RetrievePaymentLink(ctx, order.ID, userId, sum, paymentModels.TBank)
}
