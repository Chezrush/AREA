package federation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// Metadata is what a sign-in needs from a discovery document (OpenID Connect Discovery 1.0).
type Metadata struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// FetchMetadata reads the discovery document at address and requires its endpoints to be https
// URLs. The issuer is returned as it is: the provider checks it. A redirect is an error, as client
// is expected not to follow it; client also bounds the time and the size of the answer.
func FetchMetadata(ctx context.Context, client *http.Client, address string) (Metadata, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return Metadata{}, fmt.Errorf("discovery: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return Metadata{}, fmt.Errorf("discovery: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Metadata{}, fmt.Errorf("discovery: status %d", response.StatusCode)
	}
	var metadata Metadata
	if err := json.NewDecoder(response.Body).Decode(&metadata); err != nil {
		return Metadata{}, fmt.Errorf("discovery: %w", err)
	}
	if metadata.Issuer == "" {
		return Metadata{}, errors.New("discovery: no issuer")
	}
	for _, endpoint := range []string{metadata.AuthorizationEndpoint, metadata.TokenEndpoint, metadata.JWKSURI} {
		if u, err := url.Parse(endpoint); err != nil || u.Scheme != "https" || u.Host == "" {
			return Metadata{}, errors.New("discovery: an endpoint is missing or is not an https URL")
		}
	}
	return metadata, nil
}
