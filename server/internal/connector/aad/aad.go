// Package aad gives the additional data each secret column of connector is
// sealed with, so that a value copied to another row or another column does not
// open.
package aad

import "uuid"

// AccessToken is the additional data of connection_tokens.access_token.
func AccessToken(connectionID uuid.UUID) []byte {
	return data("connection_tokens.access_token", connectionID)
}

// RefreshToken is the additional data of connection_tokens.refresh_token.
func RefreshToken(connectionID uuid.UUID) []byte {
	return data("connection_tokens.refresh_token", connectionID)
}

// Secret is the additional data of connection_tokens.secret.
func Secret(connectionID uuid.UUID) []byte {
	return data("connection_tokens.secret", connectionID)
}

// CodeVerifier is the additional data of oauth_states.code_verifier.
func CodeVerifier(stateID uuid.UUID) []byte { return data("oauth_states.code_verifier", stateID) }

// Code is the additional data of oauth_states.code.
func Code(stateID uuid.UUID) []byte { return data("oauth_states.code", stateID) }

func data(column string, row uuid.UUID) []byte { return []byte(column + ":" + row.String()) }
