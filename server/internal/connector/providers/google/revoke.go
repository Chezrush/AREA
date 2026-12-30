package google

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const revokeURL = "https://oauth2.googleapis.com/revoke"

// Revoke withdraws every permission that the Google account gave to the product.
// The refresh token is sent when there is one: it outlives the access token, and
// one of them revokes both.
func Revoke(ctx context.Context, access catalog.Revocation) error {
	form := url.Values{"token": {cmp.Or(access.RefreshToken, access.AccessToken)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, revokeURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("google: build the revocation: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := access.Client.Do(req)
	if err != nil {
		return fmt.Errorf("google: revoke the token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("google: revoke the token: %w", catalog.StatusError(resp.StatusCode))
	}
	return nil
}
