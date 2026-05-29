package user

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/skakunma/FishermanTrail/pkg/jwt"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/store"
	"github.com/skakunma/FishermanTrail/pkg/types"
	"github.com/skakunma/FishermanTrail/pkg/universalManager/baseUniversalManager"
	"github.com/spf13/viper"
)

type TelegramAuthManager struct {
	botToken             string
	jwtRetriever         *jwt.JWTRetriever
	userManager          baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User]
	userAuthManager      baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth]
	userSubcriberManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription]
}

type TelegramAuthRequest struct {
	InitData string `json:"init_data"`
}

type TelegramUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func NewTelegramAuthManager(botToken string, retriever *jwt.JWTRetriever,
	userManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.User],
	userAuthManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserAuth],
	userSubcriberManager baseUniversalManager.UniversalManagerInterface[types.UUID, *userModels.UserSubscription],
) *TelegramAuthManager {
	return &TelegramAuthManager{
		botToken:             botToken,
		jwtRetriever:         retriever,
		userManager:          userManager,
		userAuthManager:      userAuthManager,
		userSubcriberManager: userSubcriberManager,
	}
}

func DefaultTelegramAuthManager() *TelegramAuthManager {
	return NewTelegramAuthManager(
		viper.GetString("services.telegram.bot_token"),
		jwt.DefaultJWTRetriever(),
		baseUniversalManager.NewUniversalManager[types.UUID, *userModels.User](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserTable, nil),
		baseUniversalManager.NewUniversalManager[types.UUID, *userModels.UserAuth](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserAuthTable, nil),
		baseUniversalManager.NewUniversalManager[types.UUID, *userModels.UserSubscription](store.GetMasterDB(), store.GetSlaveDB(), userModels.UserSubscriptionTable, nil),
	)
}

func (t *TelegramAuthManager) Auth(ctx context.Context, req TelegramAuthRequest) (string, error) {
	ok, params := t.verifyTelegramInitData(req.InitData)
	if !ok {
		return "", fmt.Errorf("invalid_init_data")
	}

	var telegramUser TelegramUser

	err := json.Unmarshal([]byte(params.Get("user")), &telegramUser)
	if err != nil {
		return "", err
	}

	records, err := t.userManager.GetRecordsWithTail(ctx, `
INNER JOIN users_auth ON users_auth.source_id = $1 AND users_auth.social_id = $2
WHERE users.id = users_auth.user_id
`, userModels.Telegram, telegramUser.ID)
	if err != nil {
		return "", err
	}

	var user *userModels.User

	if len(records) == 0 {
		username := telegramUser.Username
		if username == "" {
			username = fmt.Sprintf("t_%d", telegramUser.ID)
		}
		newUser := &userModels.User{
			ID:         types.RandomUUIDV7(),
			Username:   username,
			FirstName:  telegramUser.FirstName,
			SecondName: telegramUser.LastName,
		}
		if err := t.userManager.CreateRetrieve(ctx, newUser); err != nil {
			return "", fmt.Errorf("auto-register user: %w", err)
		}
		if err := t.userAuthManager.CreateRetrieve(ctx, &userModels.UserAuth{
			ID:       types.RandomUUIDV7(),
			UserID:   newUser.ID,
			SourceID: userModels.Telegram,
			SocialID: strconv.FormatInt(telegramUser.ID, 10),
		}); err != nil {
			return "", fmt.Errorf("auto-register user_auth: %w", err)
		}
		user = newUser
	} else {
		user = records[0]
	}

	recordsSub, err := t.userSubcriberManager.GetRecordsWithTail(ctx, "WHERE user_id = $1 AND exparation_date > $2 ORDER BY exparation_date DESC LIMIT 1", user.ID, time.Now())
	if err != nil {
		return "", err
	}

	var exp time.Time

	if len(recordsSub) > 0 {
		exp = recordsSub[0].ExparationDate
	}

	return t.jwtRetriever.GenerateJWT(jwt.Claims{
		UserId:               user.ID,
		IsAdmin:              user.IsAdmin,
		HasSubscription:      len(recordsSub) > 0,
		SubscriptionExtendAt: exp,
	})

}

func (t *TelegramAuthManager) verifyTelegramInitData(initData string) (bool, url.Values) {

	params, err := url.ParseQuery(initData)
	if err != nil {
		return false, nil
	}

	hash := params.Get("hash")
	params.Del("hash")

	var dataCheckArr []string

	for key, values := range params {
		dataCheckArr = append(dataCheckArr, fmt.Sprintf("%s=%s", key, values[0]))
	}

	sort.Strings(dataCheckArr)

	dataCheckString := strings.Join(dataCheckArr, "\n")

	secretKey := hmacSHA256([]byte("WebAppData"), []byte(t.botToken))

	calculatedHash := hmacSHA256Hex(secretKey, []byte(dataCheckString))

	return calculatedHash == hash, params
}

func hmacSHA256(key []byte, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

func hmacSHA256Hex(key []byte, data []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}
