package order

import (
	"time"

	"github.com/skakunma/FishermanTrail/pkg/types"
)

//go:generate reform

//reform:orders
type Order struct {
	ID          types.UUID `reform:"id,pk"`
	UserID      types.UUID `reform:"user_id"`
	CreatedAt   time.Time  `reform:"created_at"`
	UpdatedAt   time.Time  `reform:"updated_at"`
	TotalAmount int64      `reform:"total_amount"`
	AmoLeadID   *int64     `reform:"amo_lead_id"`
}
