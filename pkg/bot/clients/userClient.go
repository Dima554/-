package clients

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/skakunma/FishermanTrail/pkg/clients"
	helpersHttp "github.com/skakunma/FishermanTrail/pkg/helpers/http"
	"github.com/skakunma/FishermanTrail/pkg/logger"
	userModels "github.com/skakunma/FishermanTrail/pkg/models/user"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

type UserClient struct {
	client *clients.Client
}

func NewUserClient() *UserClient {
	return &UserClient{client: clients.NewBaseClient("user")}
}

type CreateUserRequest struct {
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
	SecondName string `json:"second_name"`
	Phone      string `json:"phone"`
	Status     string `json:"status"`
	TelegramID int64  `json:"telegram_id"`
}

type UserResponse struct {
	User     userModels.User
	UserAuth userModels.UserAuth
}

// CreateUser creates a user in the user-service. 409 conflicts are silently ignored.
func (c *UserClient) CreateUser(ctx context.Context, req CreateUserRequest) (types.UUID, error) {
	var resp = &helpersHttp.BaseResponse[userModels.User]{}
	data, err := c.client.WithContext(ctx).DoRequestWithoutUnmarshal("/v1/user/internal/create", http.MethodPost, req)
	if err != nil {
		// 409 conflict — user already exists, treat as success
		if strings.Contains(err.Error(), "409") {
			if logger.Logger != nil {
				logger.Logger.Warn().Msgf("userClient.CreateUser: duplicate user telegram_id=%d, ignoring", req.TelegramID)
			}
			return resp.Data.ID, nil
		}
		return resp.Data.ID, fmt.Errorf("userClient.CreateUser: %w", err)
	}
	_ = data
	return resp.Data.ID, nil
}

// GetUserByID retrieves a user by their UUID.
func (c *UserClient) GetUserByID(ctx context.Context, userID types.UUID) (*UserResponse, error) {
	var resp helpersHttp.BaseResponse[UserResponse]
	err := c.client.WithContext(ctx).DoRequest("/v1/user/internal/"+userID.String(), http.MethodGet, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("userClient.GetUserByID: %w", err)
	}
	return &resp.Data, nil
}

type userAuthResponse struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	SourceID int    `json:"source_id"`
	SocialID string `json:"social_id"`
}

type userWithAuthResponse struct {
	UserResponse
	Auth []userAuthResponse `json:"auth"`
}

type CreateSubscriptionRequest struct {
	UserID string `json:"user_id"`
}

// CreateSubscription creates a user_subscription record in the user-service (30-day default).
func (c *UserClient) CreateSubscription(ctx context.Context, userID types.UUID) error {
	req := CreateSubscriptionRequest{UserID: userID.String()}
	_, err := c.client.WithContext(ctx).DoRequestWithoutUnmarshal("/v1/user/internal/subscription", http.MethodPost, req)
	if err != nil {
		return fmt.Errorf("userClient.CreateSubscription: %w", err)
	}
	return nil
}

type UserByIdResp struct {
	User     userModels.User
	UserAuth userModels.UserAuth
}

// GetTelegramIDByUserID retrieves the Telegram ID for a given user UUID.
func (c *UserClient) GetTelegramIDByUserID(ctx context.Context, userID types.UUID) (int64, error) {
	var resp helpersHttp.BaseResponse[UserByIdResp]
	err := c.client.WithContext(ctx).DoRequest("/v1/user/internal/"+userID.String(), http.MethodGet, nil, &resp)
	if err != nil {
		return 0, fmt.Errorf("userClient.GetTelegramIDByUserID: %w", err)
	}

	// Try direct telegram_id field first
	id, _ := strconv.Atoi(resp.Data.UserAuth.SocialID)
	if id != 0 {
		return int64(id), nil
	}

	return 0, fmt.Errorf("userClient.GetTelegramIDByUserID: telegram_id not found for user %s", userID.String())
}

// GetSubscription returns the latest subscription for a user, or an error if none exists.
func (c *UserClient) GetSubscription(ctx context.Context, userID types.UUID) (*userModels.UserSubscription, error) {
	var resp helpersHttp.BaseResponse[userModels.UserSubscription]
	err := c.client.WithContext(ctx).DoRequest("/v1/user/internal/"+userID.String()+"/subscription", http.MethodGet, nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("userClient.GetSubscription: %w", err)
	}
	return &resp.Data, nil
}

func (c *UserClient) GetUserByTelegramId(ctx context.Context, telegramId int64) (userModels.User, error) {
	var resp helpersHttp.BaseResponse[userModels.User]
	err := c.client.WithContext(ctx).DoRequest("/v1/user/internal/by-telegram-id/"+strconv.FormatInt(telegramId, 10), http.MethodGet, nil, &resp)
	if err != nil {
		return resp.Data, fmt.Errorf(resp.Error)
	}

	return resp.Data, nil

}
