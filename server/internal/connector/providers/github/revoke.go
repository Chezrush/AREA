package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// Revoke deletes the token of the connection. The authorization of the whole
// application is left: another account of the product may use it.
func Revoke(ctx context.Context, access catalog.Revocation) error {
	payload, err := json.Marshal(map[string]string{"access_token": access.AccessToken})
	if err != nil {
		return fmt.Errorf("github: encode the revocation: %w", err)
	}
	address := apiURL + "/applications/" + url.PathEscape(access.ClientID) + "/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, address, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("github: build the revocation: %w", err)
	}
	req.SetBasicAuth(access.ClientID, access.ClientSecret)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "area-connector")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	resp, err := access.Client.Do(req)
	if err != nil {
		return fmt.Errorf("github: revoke the token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("github: revoke the token: %w", catalog.StatusError(resp.StatusCode))
	}
	return nil
}
