package federation

import (
	"fmt"
	"io"
)

const redacted = "[redacted]"

// Secret is a client secret. It prints, logs and marshals as "[redacted]"; only Reveal gives its
// value. The value sits behind a pointer, so that printing a struct that holds a Secret in an
// unexported field, where no method is called, shows an address.
type Secret struct{ value *string }

// NewSecret wraps value. An empty value gives the zero Secret.
func NewSecret(value string) Secret {
	if value == "" {
		return Secret{}
	}
	return Secret{value: &value}
}

// UnmarshalText lets a configuration loader fill a Secret.
func (s *Secret) UnmarshalText(text []byte) error {
	*s = NewSecret(string(text))
	return nil
}

// IsZero tells whether there is no secret.
func (s Secret) IsZero() bool { return s.value == nil }

// Reveal returns the value, for the request that proves the identity of the client.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// Format writes the placeholder, whatever the verb.
func (s Secret) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, redacted) }

// MarshalText writes the placeholder: it covers JSON and the loggers.
func (s Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }
