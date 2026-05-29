package user

import "github.com/skakunma/FishermanTrail/pkg/types"

//go:generate reform

//reform:users_auth
type UserAuth struct {
	ID       types.UUID   `reform:"id,pk"`
	UserID   types.UUID   `reform:"user_id"`
	SourceID AuthSourceId `reform:"source_id"`
	SocialID string       `reform:"social_id"`
}
