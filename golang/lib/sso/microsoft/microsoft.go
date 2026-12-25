package microsoft_sso

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const msOpenIDConfig = "https://login.microsoftonline.com/common/v2.0/.well-known/openid-configuration"

// JWKS URL for verifying the token signature
var jwksURL string

// MicrosoftUser represents the structure of Microsoft user profile data
type MicrosoftUser struct {
	OID   string `json:"id"`
	Name  string `json:"displayName"`
	Email string `json:"mail"`
}

func VerifyAccessToken(accessToken string) (*MicrosoftUser, error) {
	baseurl := "https://graph.microsoft.com/v1.0/me"

	req, err := http.NewRequest("GET", baseurl, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid token, status: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse JSON response
	var user MicrosoftUser
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &user, nil
}
