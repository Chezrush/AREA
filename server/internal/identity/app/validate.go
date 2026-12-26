package app

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Limits of the API contract, in characters.
const (
	maxEmailLength    = 254
	minPasswordLength = 12
	maxPasswordLength = 128
)

// checkLogin returns one entry per value that no account can have. The password
// has no minimum here: a short one is only wrong.
func checkLogin(email, password string) []apperr.Field {
	var fields []apperr.Field
	add := func(pointer string, code apperr.Code, message string) {
		fields = append(fields, apperr.Field{Pointer: pointer, Code: code, Message: message})
	}
	switch {
	case email == "":
		add("/email", apperr.ValidationRequired, "The email is required.")
	case utf8.RuneCountInString(email) > maxEmailLength:
		add("/email", apperr.ValidationTooLong, "The email has more than 254 characters.")
	// PostgreSQL refuses a NUL byte in a text value.
	case strings.ContainsRune(email, 0):
		add("/email", apperr.ValidationFormat, "The email is not an email address.")
	}
	return append(fields, checkPassword(password)...)
}

// checkPassword checks a password that is compared to a stored one, not chosen:
// the minimum length of registration does not apply.
func checkPassword(password string) []apperr.Field {
	switch {
	case password == "":
		return []apperr.Field{{Pointer: "/password", Code: apperr.ValidationRequired, Message: "The password is required."}}
	case utf8.RuneCountInString(password) > maxPasswordLength:
		return []apperr.Field{{Pointer: "/password", Code: apperr.ValidationTooLong, Message: "The password has more than 128 characters."}}
	}
	return nil
}

// checkRegistration returns one entry per invalid value.
func checkRegistration(email, password string) []apperr.Field {
	var fields []apperr.Field
	add := func(pointer string, code apperr.Code, message string) {
		fields = append(fields, apperr.Field{Pointer: pointer, Code: code, Message: message})
	}
	switch address, err := mail.ParseAddress(email); {
	case email == "":
		add("/email", apperr.ValidationRequired, "The email is required.")
	case utf8.RuneCountInString(email) > maxEmailLength:
		add("/email", apperr.ValidationTooLong, "The email has more than 254 characters.")
	// A bare address only: no display name, no comment, no angle brackets.
	// ASCII only: a relay without SMTPUTF8 cannot deliver to anything else.
	case err != nil || address.Address != email || strings.ContainsFunc(email, func(r rune) bool { return r > unicode.MaxASCII }):
		add("/email", apperr.ValidationFormat, "The email is not an email address.")
	}
	switch length := utf8.RuneCountInString(password); {
	case password == "":
		add("/password", apperr.ValidationRequired, "The password is required.")
	case length < minPasswordLength:
		add("/password", apperr.ValidationTooShort, "The password has fewer than 12 characters.")
	case length > maxPasswordLength:
		add("/password", apperr.ValidationTooLong, "The password has more than 128 characters.")
	}
	return fields
}
