package discord

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// Revoke deletes the webhook of the connection, which is what lets the product
// post, and revokes the tokens: one of them revokes both. They run together, so
// that neither takes the time of the other.
func Revoke(ctx context.Context, access catalog.Revocation) error {
	var webhook error
	var deletion sync.WaitGroup
	deletion.Go(func() { webhook = deleteWebhook(ctx, access) })
	tokens := revokeTokens(ctx, access)
	deletion.Wait()
	return errors.Join(webhook, tokens)
}

// deleteWebhook needs no token: the address of the webhook holds its secret.
func deleteWebhook(ctx context.Context, access catalog.Revocation) error {
	if !validWebhook(access.Secret) {
		return fmt.Errorf("discord: delete the webhook: %w", catalog.ErrNothingToRevoke)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, access.Secret, http.NoBody)
	if err != nil {
		return errors.New("discord: build the deletion of the webhook")
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := access.Client.Do(req)
	if err != nil {
		// The error of Do quotes the URL, which is the secret: keep only its cause.
		if quoted, isURL := errors.AsType[*url.Error](err); isURL {
			err = quoted.Err
		}
		return fmt.Errorf("discord: delete the webhook: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("discord: delete the webhook: %w", catalog.StatusError(resp.StatusCode))
	}
	return nil
}

func revokeTokens(ctx context.Context, access catalog.Revocation) error {
	form := url.Values{"token": {cmp.Or(access.RefreshToken, access.AccessToken)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://discord.com/api/oauth2/token/revoke", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("discord: build the revocation: %w", err)
	}
	req.SetBasicAuth(access.ClientID, access.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)
	resp, err := access.Client.Do(req)
	if err != nil {
		return fmt.Errorf("discord: revoke the token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("discord: revoke the token: %w", catalog.StatusError(resp.StatusCode))
	}
	return nil
}
