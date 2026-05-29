package user

import (
	"time"

	"github.com/skakunma/FishermanTrail/pkg/types"
)

//go:generate reform

//reform:user_subscriptions
type UserSubscription struct {
	ID             types.UUID `reform:"id,pk"`
	UserID         types.UUID `reform:"user_id"`
	ExparationDate time.Time  `reform:"exparation_date"`
}
