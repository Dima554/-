package user

//go:generate reform

//reform:auth_sources
type AuthSource struct {
	ID   int64  `reform:"id,pk"`
	Name string `reform:"name"`
}

type AuthSourceId int64

const (
	Telegram AuthSourceId = iota
)
