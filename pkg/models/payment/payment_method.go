package payment

import (
	"time"
)

//go:generate reform

//reform:payment_methods
type PaymentMethod struct {
	ID        int64     `reform:"id,pk"`
	Name      string    `reform:"name"`
	CreatedAt time.Time `reform:"created_at"`
	IsDeleted bool      `reform:"is_deleted"`
}

type PaymentMethodId int64

const (
	TBank PaymentMethodId = iota
)
