package user

import "github.com/skakunma/FishermanTrail/pkg/types"

//go:generate reform

//reform:users
type User struct {
	ID         types.UUID `reform:"id,pk"`
	Username   string     `reform:"username" binding:"required"`
	FirstName  string     `reform:"first_name" binding:"required"`
	SecondName string     `reform:"second_name" `
	IsDeleted  bool       `reform:"is_deleted"`
	IsAdmin    bool       `reform:"is_admin"`
	Phone      string     `reform:"phone" binding:"required"`
	Status     string     `reform:"status"`
}
