package payment

import (
	"time"

	"github.com/skakunma/FishermanTrail/pkg/types"
)

//go:generate reform

//reform:payments_logs
type PaymentLog struct {
	ID        types.UUID          `reform:"id,pk"`
	PaymentID types.UUID          `reform:"payment_id"`
	Metadata  types.JSONStringMap `reform:"metadata"`
	CreatedAt time.Time           `reform:"created_at"`
}
