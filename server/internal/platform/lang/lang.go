// Package lang lists the languages the server writes in. Adding one means adding it here, and its
// e-mail templates in identity/mail, which a test checks.
package lang

import (
	"slices"
	"strings"
)

// Default is the language of whoever asks for none that is supported.
const Default = "en"

// Supported returns the primary subtags of the supported languages, Default first.
func Supported() []string {
	return []string{Default, "fr"}
}

// Normalize returns the supported language of a BCP 47 tag, or Default.
func Normalize(tag string) string {
	primary, _, _ := strings.Cut(strings.ToLower(tag), "-")
	if slices.Contains(Supported(), primary) {
		return primary
	}
	return Default
}
