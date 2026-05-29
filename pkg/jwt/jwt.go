package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/spf13/viper"
)

type Claims struct {
	jwt.RegisteredClaims
	UserId               types.UUID
	IsAdmin              bool
	HasSubscription      bool
	SubscriptionExtendAt time.Time
}

type JWTRetriever struct {
	base string
}

func NewJWTRetriever(base string) *JWTRetriever {
	return &JWTRetriever{
		base: base,
	}
}

func DefaultJWTRetriever() *JWTRetriever {
	return NewJWTRetriever(viper.GetString("jwt.base"))
}

func (r *JWTRetriever) CheckJWT(jwtToken string) (*Claims, error) {
	var claims Claims
	token, err := jwt.ParseWithClaims(jwtToken, &claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(r.base), nil

	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return &claims, nil

}

func (r *JWTRetriever) GenerateJWT(claims Claims) (string, error) {
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 30)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(r.base))
}
