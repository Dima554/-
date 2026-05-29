package amoCRM

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type tokenStore struct {
	mu           sync.Mutex
	accessToken  string
	refreshToken string
	filePath     string
}

type tokenFile struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func newTokenStore(filePath, accessToken, refreshToken string) *tokenStore {
	ts := &tokenStore{
		filePath:     filePath,
		accessToken:  accessToken,
		refreshToken: refreshToken,
	}

	if filePath != "" {
		data, err := os.ReadFile(filePath)
		if err == nil {
			var f tokenFile
			if json.Unmarshal(data, &f) == nil && f.AccessToken != "" {
				ts.accessToken = f.AccessToken
				ts.refreshToken = f.RefreshToken
			}
		}
	}

	return ts
}

func (ts *tokenStore) getAccessToken() string {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.accessToken
}

func (ts *tokenStore) getRefreshToken() string {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.refreshToken
}

func (ts *tokenStore) update(access, refresh string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	ts.accessToken = access
	ts.refreshToken = refresh

	if ts.filePath == "" {
		return nil
	}

	if dir := filepath.Dir(ts.filePath); dir != "" {
		_ = os.MkdirAll(dir, 0755)
	}

	data, err := json.MarshalIndent(tokenFile{
		AccessToken:  access,
		RefreshToken: refresh,
		UpdatedAt:    time.Now(),
	}, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(ts.filePath, data, 0600)
}
