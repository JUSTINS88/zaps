package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const defaultBaseURL = "https://zaps.my.id"

func baseURL() string {
	if u := os.Getenv("ZAPS_API_URL"); u != "" {
		return u
	}
	return defaultBaseURL
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".zaps.json"), nil
}

func LoadAPIKey() string {
	if k := os.Getenv("ZAPS_API_KEY"); k != "" {
		return k
	}
	path, err := configPath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var cfg struct {
		APIKey string `json:"api_key"`
	}
	if json.Unmarshal(data, &cfg) == nil {
		return cfg.APIKey
	}
	return ""
}

func SaveAPIKey(apiKey string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(map[string]string{
		"api_key": apiKey,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func sendLinkToCreateLink(originalLink, slug string, expirationTime *time.Time) (string, error) {
	payload, err := json.Marshal(struct {
		OriginalLink   string     `json:"original_link"`
		Slug           string     `json:"slug"`
		ExpirationTime *time.Time `json:"expiration_time,omitempty"`
	}{
		OriginalLink:   originalLink,
		Slug:           slug,
		ExpirationTime: expirationTime,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, baseURL()+"/api/links", bytes.NewBuffer(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey := LoadAPIKey(); apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to connect to server")
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		var errResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errResp); err == nil && errResp.Error != "" {
			return "", fmt.Errorf("server error (%d): %s", res.StatusCode, errResp.Error)
		}
		return "", fmt.Errorf("server returned status %d", res.StatusCode)
	}

	var result struct {
		ShortURL string `json:"short_url"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode JSON")
	}

	return result.ShortURL, nil
}

func registerUser(email, password string) error {
	payload, err := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
	})
	if err != nil {
		return err
	}

	res, err := http.Post(baseURL()+"/register", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to connect to server")
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var errResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errResp); err == nil && errResp.Error != "" {
			return fmt.Errorf("register failed (%d): %s", res.StatusCode, errResp.Error)
		}
		return fmt.Errorf("register failed with status %d", res.StatusCode)
	}
	return nil
}

func loginAndFetchAPIKey(email, password string) (string, error) {
	payload, err := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
	})
	if err != nil {
		return "", err
	}

	res, err := http.Post(baseURL()+"/login", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return "", fmt.Errorf("failed to connect to server")
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errResp); err == nil && errResp.Error != "" {
			return "", fmt.Errorf("login failed (%d): %s", res.StatusCode, errResp.Error)
		}
		return "", fmt.Errorf("login failed with status %d", res.StatusCode)
	}

	var loginResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&loginResp); err != nil || loginResp.AccessToken == "" {
		return "", fmt.Errorf("invalid login response")
	}

	keyReq, err := http.NewRequest(http.MethodPost, baseURL()+"/api/key", nil)
	if err != nil {
		return "", err
	}
	keyReq.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)

	keyRes, err := http.DefaultClient.Do(keyReq)
	if err != nil {
		return "", fmt.Errorf("failed to request API key")
	}
	defer keyRes.Body.Close()

	if keyRes.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("failed to generate API key (status %d)", keyRes.StatusCode)
	}

	var keyResp struct {
		APIKey string `json:"api_key"`
	}
	if err := json.NewDecoder(keyRes.Body).Decode(&keyResp); err != nil || keyResp.APIKey == "" {
		return "", fmt.Errorf("invalid API key response")
	}

	if err := SaveAPIKey(keyResp.APIKey); err != nil {
		return "", fmt.Errorf("failed to save API key: %w", err)
	}

	return keyResp.APIKey, nil
}
