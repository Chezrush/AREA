// Package store persists the connector data in PostgreSQL.
package store

import "uuid"

// The functions below give the additional data each secret column is sealed
// with, so that a value copied to another row or another column does not open.

// AccessTokenAAD is the additional data of connection_tokens.access_token.
func AccessTokenAAD(connectionID uuid.UUID) []byte {
	return aad("connection_tokens.access_token", connectionID)
}

// RefreshTokenAAD is the additional data of connection_tokens.refresh_token.
func RefreshTokenAAD(connectionID uuid.UUID) []byte {
	return aad("connection_tokens.refresh_token", connectionID)
}

// CodeVerifierAAD is the additional data of oauth_states.code_verifier.
func CodeVerifierAAD(stateID uuid.UUID) []byte {
	return aad("oauth_states.code_verifier", stateID)
}

func aad(column string, row uuid.UUID) []byte { return []byte(column + ":" + row.String()) }
