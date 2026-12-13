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
