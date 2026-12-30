// Package authkit is the identity library of AREA (ADR 0027): accounts, sessions, second factor,
// sign-in providers and platform roles.
//
// It is a module of its own and imports nothing from the server. The server gives it storage,
// password hashing, randomness, encryption, the clock, outbound HTTP and e-mail through small
// interfaces.
package authkit
