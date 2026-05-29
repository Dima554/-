package payment

import (
	"time"

	"github.com/skakunma/FishermanTrail/pkg/types"
)

//go:generate reform

//reform:payments
type Payment struct {
	ID              types.UUID      `reform:"id,pk"`
	Amount          float64         `reform:"amount" binding:"required"`
	CreatedAt       time.Time       `reform:"created_at"`
	UserID          types.UUID      `reform:"user_id" binding:"required"`
	OrderID         types.UUID      `reform:"order_id" binding:"required"`
	PaymentMethodID PaymentMethodId `reform:"payment_method_id" binding:"required"`
	Confirmed       bool            `reform:"confirmed"`
	Status          PaymentStatus   `reform:"status"`
	UpdatedAt       time.Time       `reform:"updated_at"`
	TBankPaymentId  string          `reform:"tbank_payment_id"`
}

type PaymentStatus string

const (
	// платеж создан
	PaymentStatusNew PaymentStatus = "NEW"

	// форма оплаты открыта
	PaymentStatusFormShowed PaymentStatus = "FORM_SHOWED"

	// деньги заблокированы (двухстадийная оплата)
	PaymentStatusAuthorized PaymentStatus = "AUTHORIZED"

	// ✅ деньги списаны, заказ оплачен
	PaymentStatusConfirmed PaymentStatus = "CONFIRMED"

	// платеж отклонён
	PaymentStatusRejected PaymentStatus = "REJECTED"

	// отменён
	PaymentStatusCanceled PaymentStatus = "CANCELED"

	// истекло время оплаты
	PaymentStatusDeadlineExpired PaymentStatus = "DEADLINE_EXPIRED"

	// возврат
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)
