package google

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// recipientPattern is the one of the manifest for a single address. It has no
// space, line break, comma nor bracket, which would add a header or a recipient.
var recipientPattern = regexp.MustCompile("^[A-Za-z0-9.!#$%&'*+/=?^_`{|}~\\-]{1,64}@[A-Za-z0-9\\-]{1,63}(\\.[A-Za-z0-9\\-]{1,63})+$")

const (
	// maxAddress is the longest address that an email server takes.
	maxAddress = 254
	// wordBytes is how much of a subject one encoded word holds, for lines of 76
	// characters at most; bodyLine is the length of a line of the body.
	wordBytes = 39
	bodyLine  = 76
	eol       = "\r\n"
)

// SendEmail sends a text email from the Gmail address of the user. It takes no
// idempotency key: Gmail has none for an email.
func SendEmail(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	given, _ := call.Params["to"].(string)
	recipients := strings.Split(given, ",")
	for i, one := range recipients {
		one = strings.Trim(one, " ")
		if !recipientPattern.MatchString(one) || len(one) > maxAddress {
			return nil, apperr.New(apperr.WorkflowInvalidParam, "The recipients are email addresses separated by commas.")
		}
		recipients[i] = one
	}
	subject, _ := call.Params["subject"].(string)
	body, _ := call.Params["body"].(string)
	payload, err := json.Marshal(map[string]string{"raw": base64.URLEncoding.EncodeToString([]byte(compose(recipients, subject, body)))})
	if err != nil {
		return nil, fmt.Errorf("google: encode the email: %w", err)
	}
	var sent struct {
		ID string `json:"id"`
	}
	status, err := send(ctx, call, http.MethodPost, gmailURL+"/messages/send", payload, &sent)
	// The email has left once Gmail accepts it: an unreadable answer must not
	// fail the step, which could then send it again.
	if err != nil && (status < 200 || status >= 300) {
		return nil, err
	}
	outputs := map[string]any{}
	if sent.ID != "" {
		outputs["message_id"] = sent.ID
	}
	return outputs, nil
}

// compose writes a text email. Gmail adds the sender and the date. Everything
// that comes from the workflow is encoded but the addresses, which are checked.
func compose(recipients []string, subject, body string) string {
	text := strings.ReplaceAll(strings.ReplaceAll(body, eol, "\n"), "\n", eol)
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	var lines []string
	for line := range slices.Chunk([]byte(encoded), bodyLine) {
		lines = append(lines, string(line))
	}
	return "To: " + strings.Join(recipients, ","+eol+" ") + eol +
		"Subject: " + encodedWords(singleLine(subject)) + eol +
		"MIME-Version: 1.0" + eol +
		"Content-Type: text/plain; charset=UTF-8" + eol +
		"Content-Transfer-Encoding: base64" + eol + eol +
		strings.Join(lines, eol) + eol
}

// encodedWords writes the text of a header as RFC 2047 does, on several lines. No
// word cuts a character.
func encodedWords(text string) string {
	var words []string
	for text != "" {
		end := min(wordBytes, len(text))
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end--
		}
		words = append(words, "=?UTF-8?B?"+base64.StdEncoding.EncodeToString([]byte(text[:end]))+"?=")
		text = text[end:]
	}
	return strings.Join(words, eol+" ")
}
