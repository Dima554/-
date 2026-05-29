package amoCRM

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/spf13/viper"
	amocrm "github.com/whatcrm/go-amocrm"
	"github.com/whatcrm/go-amocrm/models"
)

// pipelineStatuses is shared across all Service instances within a process.
var pipelineStatuses = make(map[string]int)

type Service struct {
	api    *amocrm.API
	tokens *tokenStore
}

func NewService() *Service {
	host := viper.GetString("services.amo_crm.host")
	integrationID := viper.GetString("services.amo_crm.integration_id")
	secretKey := viper.GetString("services.amo_crm.secret_key")
	redirectURI := viper.GetString("services.amo_crm.redirect_uri")
	accessToken := viper.GetString("services.amo_crm.long_token")
	refreshToken := viper.GetString("services.amo_crm.refresh_token")
	tokenFile := viper.GetString("services.amo_crm.token_file")

	tokens := newTokenStore(tokenFile, accessToken, refreshToken)

	api := amocrm.NewAPI(integrationID, secretKey, redirectURI)
	_ = api.SetOptions(host, tokens.getAccessToken(), false)

	return &Service{api: api, tokens: tokens}
}

// withAutoRefresh runs fn and, on a 401 error, refreshes the token and retries once.
func (s *Service) withAutoRefresh(fn func() error) error {
	err := fn()
	if err == nil {
		return nil
	}
	if !isTokenError(err) {
		return err
	}
	if refreshErr := s.refreshToken(); refreshErr != nil {
		return fmt.Errorf("%w (token refresh failed: %v)", err, refreshErr)
	}
	return fn()
}

func isTokenError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "401") || strings.Contains(msg, "unauthorized")
}

type refreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Token        string `json:"token"`
}

func (s *Service) refreshToken() error {
	// Try OAuth2 first — it issues a proper RS256 API token.
	if err := s.refreshTokenViaOAuth2(); err == nil {
		return nil
	} else {
		fmt.Printf("WARNING: amoCRM OAuth2 refresh failed, falling back to session cookie: %v\n", err)
	}
	// Fallback: session-cookie refresh (issues HS256 internal token, may not work for all endpoints).
	sessionCookie := viper.GetString("services.amo_crm.session_cookie")
	if sessionCookie != "" {
		return s.refreshTokenViaCookie(sessionCookie)
	}
	return fmt.Errorf("amoCRM: no refresh method available")
}

// refreshTokenViaCookie issues a new access token using an active AmoCRM web session.
// AmoCRM access tokens expire in ~40 min; this endpoint renews them without OAuth2 credentials.
func (s *Service) refreshTokenViaCookie(sessionCookie string) error {
	host := viper.GetString("services.amo_crm.host")
	url := fmt.Sprintf("https://%s/ajax/v4/airewriter/issue_token", host)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer([]byte{}))
	if err != nil {
		return fmt.Errorf("amoCRM cookieRefresh request: %w", err)
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Cookie", sessionCookie)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("amoCRM cookieRefresh do: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("amoCRM cookieRefresh status %d: %s", resp.StatusCode, string(body))
	}

	// Response may be {"access_token":"..."} or {"token":"..."} or a raw JWT string.
	var result refreshTokenResponse
	if jsonErr := json.Unmarshal(body, &result); jsonErr == nil {
		if result.AccessToken != "" {
			return s.applyNewAccessToken(result.AccessToken, result.RefreshToken)
		}
		if result.Token != "" {
			return s.applyNewAccessToken(result.Token, "")
		}
	}
	// Fallback: treat body as a raw token string.
	raw := strings.TrimSpace(string(body))
	if raw != "" && !strings.HasPrefix(raw, "{") {
		return s.applyNewAccessToken(raw, "")
	}
	return fmt.Errorf("amoCRM cookieRefresh: cannot parse token from response: %s", string(body))
}

func (s *Service) applyNewAccessToken(accessToken, refreshToken string) error {
	host := viper.GetString("services.amo_crm.host")
	if refreshToken == "" {
		refreshToken = s.tokens.getRefreshToken()
	}
	if err := s.tokens.update(accessToken, refreshToken); err != nil {
		fmt.Printf("WARNING: amoCRM: failed to persist tokens: %v\n", err)
	}
	_ = s.api.SetOptions(host, accessToken, false)
	return nil
}

func (s *Service) refreshTokenViaOAuth2() error {
	host := viper.GetString("services.amo_crm.host")

	payload := map[string]string{
		"client_id":     viper.GetString("services.amo_crm.integration_id"),
		"client_secret": viper.GetString("services.amo_crm.secret_key"),
		"grant_type":    "refresh_token",
		"refresh_token": s.tokens.getRefreshToken(),
		"redirect_uri":  viper.GetString("services.amo_crm.redirect_uri"),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("amoCRM OAuth2 refreshToken marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("https://%s/oauth2/access_token", host),
		bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("amoCRM OAuth2 refreshToken request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("amoCRM OAuth2 refreshToken do: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("amoCRM OAuth2 refreshToken status %d: %s", resp.StatusCode, string(body))
	}

	var result refreshTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("amoCRM OAuth2 refreshToken unmarshal: %w", err)
	}
	if result.AccessToken == "" {
		return fmt.Errorf("amoCRM OAuth2 refreshToken: empty access token in response")
	}

	return s.applyNewAccessToken(result.AccessToken, result.RefreshToken)
}

// ExchangeAuthCode exchanges an OAuth2 authorization code for new access+refresh tokens
// and persists them via the token store.
func (s *Service) ExchangeAuthCode(code string) error {
	host := viper.GetString("services.amo_crm.host")

	payload := map[string]string{
		"client_id":     viper.GetString("services.amo_crm.integration_id"),
		"client_secret": viper.GetString("services.amo_crm.secret_key"),
		"grant_type":    "authorization_code",
		"code":          code,
		"redirect_uri":  viper.GetString("services.amo_crm.redirect_uri"),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("amoCRM ExchangeAuthCode marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("https://%s/oauth2/access_token", host),
		bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("amoCRM ExchangeAuthCode request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("amoCRM ExchangeAuthCode do: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("amoCRM ExchangeAuthCode status %d: %s", resp.StatusCode, string(body))
	}

	var result refreshTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("amoCRM ExchangeAuthCode unmarshal: %w", err)
	}
	if result.AccessToken == "" {
		return fmt.Errorf("amoCRM ExchangeAuthCode: empty access token in response")
	}

	return s.applyNewAccessToken(result.AccessToken, result.RefreshToken)
}

type pipelineStatusesResponse struct {
	Embedded struct {
		Statuses []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"statuses"`
	} `json:"_embedded"`
}

// LoadPipelineStatuses fetches all statuses for the given pipeline from amoCRM
// and stores them in-memory by lowercase name, same as the reference implementation.
func (s *Service) LoadPipelineStatuses(ctx context.Context, pipelineID int) error {
	return s.withAutoRefresh(func() error {
		return s.loadPipelineStatusesDo(ctx, pipelineID)
	})
}

func (s *Service) loadPipelineStatusesDo(ctx context.Context, pipelineID int) error {
	host := viper.GetString("services.amo_crm.host")
	url := fmt.Sprintf("https://%s/api/v4/leads/pipelines/%d/statuses", host, pipelineID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("amoCRM LoadPipelineStatuses: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.tokens.getAccessToken())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("amoCRM LoadPipelineStatuses: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("amoCRM LoadPipelineStatuses: status %d: %s", resp.StatusCode, string(body))
	}

	var parsed pipelineStatusesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("amoCRM LoadPipelineStatuses unmarshal: %w", err)
	}

	for _, st := range parsed.Embedded.Statuses {
		pipelineStatuses[strings.ToLower(st.Name)] = st.ID
	}
	return nil
}

// getStatusID returns the status ID by name (case-insensitive), or an error if not found.
func (s *Service) getStatusID(name string) (int, error) {
	if id, ok := pipelineStatuses[strings.ToLower(name)]; ok {
		return id, nil
	}
	return 0, fmt.Errorf("amoCRM: pipeline status %q not found (pipeline statuses loaded: %d)", name, len(pipelineStatuses))
}

// FindContactByPhone searches amoCRM for a contact by phone number.
// Returns (0, nil) if not found.
func (s *Service) FindContactByPhone(ctx context.Context, phone string) (int64, error) {
	var contacts []models.Contact
	err := s.withAutoRefresh(func() error {
		var e error
		contacts, e = s.api.Get().Contacts("", &amocrm.Params{Query: phone})
		return e
	})
	if err != nil || len(contacts) == 0 {
		return 0, nil
	}
	return int64(contacts[0].ID), nil
}

// FindOrCreateContact returns an existing contact ID by phone or creates a new one.
func (s *Service) FindOrCreateContact(ctx context.Context, firstName, lastName, phone string) (int64, error) {
	id, err := s.FindContactByPhone(ctx, phone)
	if err != nil {
		return 0, err
	}
	if id != 0 {
		return id, nil
	}
	return s.CreateContact(ctx, firstName, lastName, phone)
}

// CreateContact creates a contact in amoCRM and returns the contact ID.
func (s *Service) CreateContact(ctx context.Context, firstName, lastName, phone string) (int64, error) {
	name := firstName
	if lastName != "" {
		name = firstName + " " + lastName
	}

	contact := models.Contact{
		Name: name,
		CustomFieldsValues: []models.CustomFields{
			{
				FieldCode: "PHONE",
				Values:    []models.CustomFieldsValues{{Value: phone}},
			},
		},
	}

	var contactID int64
	err := s.withAutoRefresh(func() error {
		resp, e := s.api.Create().Contact([]models.Contact{contact})
		if e != nil {
			return e
		}
		if len(resp.Embedded.Contacts) == 0 {
			return fmt.Errorf("amoCRM CreateContact: empty response")
		}
		contactID = int64(resp.Embedded.Contacts[0].ID)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("amoCRM CreateContact: %w", err)
	}
	return contactID, nil
}

// FindOrUpdateClosingInvoice updates the given lead's status to "закрытие счета" if existingLeadID
// is non-nil, otherwise creates a new lead in that status and returns its ID.
func (s *Service) FindOrUpdateClosingInvoice(ctx context.Context, name string, price, contactID int64, existingLeadID *int64) (int64, error) {
	statusID, err := s.getStatusID(ClosePipeline)
	if err != nil {
		return 0, err
	}

	if existingLeadID != nil {
		return s.moveLeadToStatus(ctx, *existingLeadID, statusID)
	}

	return s.CreateClosingInvoice(ctx, name, price, contactID, statusID)
}

// UpdateLeadStatus updates a lead's status in amoCRM.
func (s *Service) UpdateLeadStatus(ctx context.Context, leadID int64, statusID int) error {
	lead := &models.Lead{ID: int(leadID), StatusID: statusID}
	return s.withAutoRefresh(func() error {
		_, err := s.api.Update().Lead(fmt.Sprintf("%d", leadID), lead, nil)
		return err
	})
}

// CreateLead creates a lead in the prepay pipeline linked to a contact.
func (s *Service) CreateLead(ctx context.Context, name string, price, contactID int64) (int64, error) {
	statusID, err := s.getStatusID(PrepayPipeline)
	if err != nil {
		return 0, err
	}
	return s.CreateClosingInvoice(ctx, name, price, contactID, statusID)
}

// moveLeadToStatus moves a lead to the given status (internal helper).
func (s *Service) moveLeadToStatus(ctx context.Context, leadID int64, statusID int) (int64, error) {
	lead := &models.Lead{
		ID:       int(leadID),
		StatusID: statusID,
	}
	err := s.withAutoRefresh(func() error {
		_, err := s.api.Update().Lead(fmt.Sprintf("%d", leadID), lead, nil)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("amoCRM moveLeadToStatus: %w", err)
	}
	return leadID, nil
}

type amoLeadCreatePayload struct {
	Name         string           `json:"name,omitempty"`
	Price        int64            `json:"price,omitempty"`
	StatusID     int              `json:"status_id,omitempty"`
	CustomFields []amoCustomField `json:"custom_fields_values,omitempty"`
	Embedded     amoLeadEmbedded  `json:"_embedded"`
}

type amoCustomField struct {
	FieldID int             `json:"field_id"`
	Values  []amoFieldValue `json:"values"`
}

type amoFieldValue struct {
	Value string `json:"value"`
}

type amoLeadEmbedded struct {
	Contacts []amoContact `json:"contacts"`
}

type amoContact struct {
	ID int `json:"id"`
}

type amoLeadCreateResponse struct {
	Embedded struct {
		Leads []struct {
			ID int `json:"id"`
		} `json:"leads"`
	} `json:"_embedded"`
}

// CreateClosingInvoice creates a lead in "закрытие счета" status via direct HTTP so errors are fully visible.
func (s *Service) CreateClosingInvoice(ctx context.Context, name string, price, contactID int64, statusID int) (int64, error) {
	var result int64
	err := s.withAutoRefresh(func() error {
		var e error
		result, e = s.createClosingInvoiceDo(ctx, name, price, contactID, statusID)
		return e
	})
	return result, err
}

func (s *Service) createClosingInvoiceDo(ctx context.Context, name string, price, contactID int64, statusID int) (int64, error) {
	payload := amoLeadCreatePayload{
		Name:     name,
		Price:    price,
		StatusID: statusID,
		CustomFields: []amoCustomField{
			{
				FieldID: viper.GetInt("services.amo_crm.prepay_field_id"),
				Values:  []amoFieldValue{{Value: viper.GetString("services.amo_crm.subscribe_prepay_value")}},
			},
			{
				FieldID: viper.GetInt("services.amo_crm.type_field_id"),
				Values:  []amoFieldValue{{Value: viper.GetString("services.amo_crm.subscribe_value")}},
			},
		},
		Embedded: amoLeadEmbedded{
			Contacts: []amoContact{{ID: int(contactID)}},
		},
	}

	data, err := json.Marshal([]amoLeadCreatePayload{payload})
	if err != nil {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice marshal: %w", err)
	}

	host := viper.GetString("services.amo_crm.host")
	url := fmt.Sprintf("https://%s/api/v4/leads", host)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(data))
	if err != nil {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.tokens.getAccessToken())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice do: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice status %d: %s", resp.StatusCode, string(body))
	}

	var parsed amoLeadCreateResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice unmarshal: %w", err)
	}
	if len(parsed.Embedded.Leads) == 0 {
		return 0, fmt.Errorf("amoCRM CreateClosingInvoice: empty response body: %s", string(body))
	}
	return int64(parsed.Embedded.Leads[0].ID), nil
}

type addNotePayload struct {
	EntityID int64  `json:"entity_id"`
	NoteType string `json:"note_type"`
	Params   struct {
		Text string `json:"text"`
	} `json:"params"`
}

// AddNoteToLead adds a text note to a lead.
func (s *Service) AddNoteToLead(ctx context.Context, leadID int64, text string) error {
	return s.withAutoRefresh(func() error {
		return s.addNoteToLeadDo(ctx, leadID, text)
	})
}

func (s *Service) addNoteToLeadDo(ctx context.Context, leadID int64, text string) error {
	note := addNotePayload{
		EntityID: leadID,
		NoteType: "common",
	}
	note.Params.Text = text

	data, err := json.Marshal([]addNotePayload{note})
	if err != nil {
		return fmt.Errorf("amoCRM AddNoteToLead marshal: %w", err)
	}

	host := viper.GetString("services.amo_crm.host")
	url := fmt.Sprintf("https://%s/api/v4/leads/%d/notes", host, leadID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("amoCRM AddNoteToLead request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.tokens.getAccessToken())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("amoCRM AddNoteToLead: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("amoCRM AddNoteToLead: status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}
