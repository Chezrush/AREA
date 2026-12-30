package password

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of the API contract, in characters.
const (
	maxEmailLength    = 254
	minPasswordLength = 12
	maxPasswordLength = 128
	maxKeyLength      = 255
)

// checkLogin returns one entry per value that no account can have. The password
// has no minimum here: a short one is only wrong.
func checkLogin(email, password string) ValidationError {
	var invalid ValidationError
	switch {
	case email == "":
		invalid = append(invalid, Violation{FieldEmail, Required})
	case utf8.RuneCountInString(email) > maxEmailLength:
		invalid = append(invalid, Violation{FieldEmail, TooLong})
	// PostgreSQL refuses a NUL byte in a text value.
	case strings.ContainsRune(email, 0):
		invalid = append(invalid, Violation{FieldEmail, Format})
	}
	return append(invalid, checkPassword(password)...)
}

// checkPassword checks a password that is compared to a stored one, not chosen:
// the minimum length of registration does not apply.
func checkPassword(password string) ValidationError {
	switch {
	case password == "":
		return ValidationError{{FieldPassword, Required}}
	case utf8.RuneCountInString(password) > maxPasswordLength:
		return ValidationError{{FieldPassword, TooLong}}
	}
	return nil
}

// checkRegistration returns one entry per invalid value.
func checkRegistration(email, password string) ValidationError {
	var invalid ValidationError
	switch address, err := mail.ParseAddress(email); {
	case email == "":
		invalid = append(invalid, Violation{FieldEmail, Required})
	case utf8.RuneCountInString(email) > maxEmailLength:
		invalid = append(invalid, Violation{FieldEmail, TooLong})
	// A bare address only: no display name, no comment, no angle brackets.
	// ASCII only: a relay without SMTPUTF8 cannot deliver to anything else.
	case err != nil || address.Address != email || strings.ContainsFunc(email, func(r rune) bool { return r > unicode.MaxASCII }):
		invalid = append(invalid, Violation{FieldEmail, Format})
	}
	switch length := utf8.RuneCountInString(password); {
	case password == "":
		invalid = append(invalid, Violation{FieldPassword, Required})
	case length < minPasswordLength:
		invalid = append(invalid, Violation{FieldPassword, TooShort})
	case length > maxPasswordLength:
		invalid = append(invalid, Violation{FieldPassword, TooLong})
	}
	return invalid
}
