package tbank

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/skakunma/FishermanTrail/pkg/clients"
)

type Service struct {
	client *clients.Client
}

func NewService() *Service {
	client := clients.NewBaseClient("TBank")
	return &Service{client: client}
}

type InitSuccessResponse struct {
	Success     bool   `json:"Success"`
	ErrorCode   string `json:"ErrorCode"`
	TerminalKey string `json:"TerminalKey"`
	Status      string `json:"Status"`
	PaymentId   string `json:"PaymentId"`
	OrderId     string `json:"OrderId"`
	Amount      int    `json:"Amount"`
	PaymentURL  string `json:"PaymentURL"`
	Message     string `json:"Message"`
}

type InitPaymentRequest struct {
	TerminalKey     string
	Amount          int
	OrderId         string
	Token           string
	NotificationURL string
	Description     string
}

func (i InitPaymentRequest) MakeToMap() map[string]string {
	return map[string]string{
		"TerminalKey":     i.TerminalKey,
		"Amount":          strconv.Itoa(i.Amount),
		"OrderId":         i.OrderId,
		"NotificationURL": i.NotificationURL,
		"Description":     i.Description,
	}

}

func (s *Service) GetBaseHeaders() http.Header {
	return http.Header{
		"Content-Type": {"application/json"},
		"Accept":       {"application/json"},
	}
}

func (s *Service) InitPayment(ctx context.Context, req InitPaymentRequest) (InitSuccessResponse, error) {
	var resp InitSuccessResponse

	err := s.client.WithContext(ctx).WithHeaders(s.GetBaseHeaders()).DoRequest("/v2/Init", "POST", req, &resp)
	if err != nil {
		return resp, err
	}

	return resp, nil
}

type getStateRequest struct {
	TerminalKey string `json:"TerminalKey"`
	PaymentId   string `json:"PaymentId"`
	Token       string `json:"Token"`
}

type GetStateResponse struct {
	Success   bool   `json:"Success"`
	ErrorCode string `json:"ErrorCode"`
	Message   string `json:"Message"`
	Status    string `json:"Status"`
	PaymentId string `json:"PaymentId"`
	OrderId   string `json:"OrderId"`
	Amount    int64  `json:"Amount"`
}

func (s *Service) GetPaymentState(ctx context.Context, terminalKey, password, paymentId string) (GetStateResponse, error) {
	params := map[string]string{
		"TerminalKey": terminalKey,
		"PaymentId":   paymentId,
	}
	token := buildToken(params, password)

	req := getStateRequest{
		TerminalKey: terminalKey,
		PaymentId:   paymentId,
		Token:       token,
	}

	var resp GetStateResponse
	err := s.client.WithContext(ctx).WithHeaders(s.GetBaseHeaders()).DoRequest("/v2/GetState", http.MethodPost, req, &resp)
	if err != nil {
		return resp, fmt.Errorf("tbank GetPaymentState: %w", err)
	}
	return resp, nil
}

type cancelPaymentRequest struct {
	TerminalKey string `json:"TerminalKey"`
	PaymentId   string `json:"PaymentId"`
	Token       string `json:"Token"`
}

type cancelPaymentResponse struct {
	Success   bool   `json:"Success"`
	ErrorCode string `json:"ErrorCode"`
	Message   string `json:"Message"`
	Status    string `json:"Status"`
}

func (s *Service) CancelPayment(ctx context.Context, terminalKey, password, paymentId string) error {
	params := map[string]string{
		"TerminalKey": terminalKey,
		"PaymentId":   paymentId,
	}
	token := buildToken(params, password)

	req := cancelPaymentRequest{
		TerminalKey: terminalKey,
		PaymentId:   paymentId,
		Token:       token,
	}

	var resp cancelPaymentResponse
	err := s.client.WithContext(ctx).WithHeaders(s.GetBaseHeaders()).DoRequest("/v2/Cancel", http.MethodPost, req, &resp)
	if err != nil {
		return fmt.Errorf("tbank CancelPayment: %w", err)
	}
	if !resp.Success {
		return fmt.Errorf("tbank CancelPayment error %s: %s", resp.ErrorCode, resp.Message)
	}
	return nil
}

func buildToken(params map[string]string, password string) string {
	params["Password"] = password
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(params[k])
	}
	sum := sha256.Sum256([]byte(b.String()))
	delete(params, "Password")
	return hex.EncodeToString(sum[:])
}
