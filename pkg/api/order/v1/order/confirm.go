package order

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	botClients "github.com/skakunma/FishermanTrail/pkg/bot/clients"
	baseclients "github.com/skakunma/FishermanTrail/pkg/clients"
	"github.com/skakunma/FishermanTrail/pkg/clients/amoCRM"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	orderModels "github.com/skakunma/FishermanTrail/pkg/models/order"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
)

type ConfirmOrderEndpoint struct {
	orderManager  baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Order]
	orderProducts baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.OrderProduct]
	userCli       *botClients.UserClient
	botCli        *baseclients.Client
	amoCli        *amoCRM.Service
}

func NewConfirmOrderEndpoint(
	orderManager baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.Order],
	orderProducts baseUniversalManager.UniversalManagerInterface[types.UUID, *orderModels.OrderProduct],
) ConfirmOrderEndpoint {
	return ConfirmOrderEndpoint{
		orderManager:  orderManager,
		orderProducts: orderProducts,
		userCli:       botClients.NewUserClient(),
		botCli:        baseclients.NewBaseClient("bot"),
		amoCli:        amoCRM.NewService(),
	}
}

type ConfirmOrderRequest struct {
	OrderId types.UUID `json:"order_id"`
}

func (C ConfirmOrderEndpoint) Handle(c *fiber.Ctx) error {
	var req ConfirmOrderRequest
	var resp = &helpersHttp.BaseResponseWithoutObject{}

	if err := c.BodyParser(&req); err != nil {
		return helpersHttp.SendResponseWithError(c, fiber.StatusBadRequest, err, resp)
	}

	if err := C.Process(c.Context(), req.OrderId); err != nil {
		return helpersHttp.SendResponseWithError(c, fiber.StatusInternalServerError, err, resp)
	}

	resp.Success = true
	return helpersHttp.SendResponse(c, fiber.StatusOK, resp)
}

func (C ConfirmOrderEndpoint) Process(ctx context.Context, orderId types.UUID) error {
	var order orderModels.Order
	if err := C.orderManager.GetOneRetrieve(ctx, orderId, &order); err != nil {
		return fmt.Errorf("error in get order: %w", err)
	}

	userResp, err := C.userCli.GetUserByID(ctx, order.UserID)
	if err != nil {
		return fmt.Errorf("error in get user: %w", err)
	}
	user := userResp.User

	orderProducts, err := C.orderProducts.GetRecordsWithTail(ctx, "WHERE order_id = $1", orderId)
	if err != nil {
		return fmt.Errorf("error in get order products: %w", err)
	}

	contactID, amoErr := C.amoCli.FindOrCreateContact(ctx, user.FirstName, user.SecondName, user.Phone)
	if amoErr != nil {
		fmt.Printf("[confirm] amoCRM FindOrCreateContact: %v\n", amoErr)
	} else {
		noteTextFirst := fmt.Sprintf(
			"Новый заказ от %s %s (тел: %s)\nСумма: %.2f руб.",
			user.FirstName, user.SecondName, user.Phone,
			float64(order.TotalAmount)/100,
		)

		leadID, err := C.amoCli.FindOrUpdateClosingInvoice(ctx, noteTextFirst, order.TotalAmount, contactID, order.AmoLeadID)
		if err != nil {
			fmt.Printf("[confirm] amoCRM FindOrUpdateClosingInvoice: %v\n", err)
		} else {
			if order.AmoLeadID == nil {
				order.AmoLeadID = &leadID
				if err := C.orderManager.UpdateRetrieve(ctx, &order); err != nil {
					fmt.Printf("[confirm] save amo_lead_id: %v\n", err)
				}
			}

			productLines := make([]string, 0, len(orderProducts))
			for _, p := range orderProducts {
				productLines = append(productLines, fmt.Sprintf("%s x%d (%.2f руб.)", p.ProductName, p.Quantity, p.ProductPrice/100))
			}
			noteText := fmt.Sprintf(
				"Новый заказ от %s %s (тел: %s)\nПродукты: %s\nСумма: %.2f руб.",
				user.FirstName, user.SecondName, user.Phone,
				strings.Join(productLines, ", "),
				float64(order.TotalAmount)/100,
			)
			if err := C.amoCli.AddNoteToLead(ctx, leadID, noteText); err != nil {
				fmt.Printf("[confirm] amoCRM AddNoteToLead: %v\n", err)
			}
		}
	}

	hasSubscription := false
	for _, p := range orderProducts {
		if p.ProductType == orderModels.ProductTypeSubscription {
			hasSubscription = true
			break
		}
	}

	if hasSubscription {
		payload := map[string]string{"user_id": order.UserID.String(), "order_id": order.ID.String()}
		if err := C.botCli.WithContext(ctx).DoRequest("/internal/subscription/activate", http.MethodPost, payload, nil); err != nil {
			return fmt.Errorf("error in send push notification: %w", err)
		}
	} else if len(orderProducts) > 0 {
		text := buildProductPushText(order, orderProducts)
		pushPayload := map[string]string{
			"user_id": order.UserID.String(),
			"text":    text,
		}
		if err := C.botCli.WithContext(ctx).DoRequest("/internal/push", http.MethodPost, pushPayload, nil); err != nil {
			return fmt.Errorf("error sending product push: %w", err)
		}
	}

	return nil
}

func buildProductPushText(order orderModels.Order, products []*orderModels.OrderProduct) string {
	lines := make([]string, 0, len(products))
	for _, p := range products {
		lines = append(lines, fmt.Sprintf("• %s x%d (%.2f руб.)", p.ProductName, p.Quantity, p.ProductPrice/100))
	}
	return fmt.Sprintf(
		"✅ Заказ подтверждён!\n\nТовары:\n%s\n\nСумма: %.2f руб.",
		strings.Join(lines, "\n"),
		float64(order.TotalAmount)/100,
	)
}
