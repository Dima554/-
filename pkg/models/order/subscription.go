package order

import "github.com/skakunma/FishermanTrail/pkg/types"

//go:generate reform

//reform:subscriptions
type Subscription struct {
	ID     types.UUID `reform:"id,pk"`
	Name   string     `reform:"name"`
	Price  int64      `reform:"price"`
	Period int64      `reform:"period"`
}
