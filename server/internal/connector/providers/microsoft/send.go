package microsoft

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// recipientPattern is the one of the manifest for a single address.
var recipientPattern = regexp.MustCompile(`^[^\s@,;:<>()"\\]+@[^\s@,;:<>()"\\]+\.[^\s@,;:<>()"\\]+$`)

type address struct {
	Address string `json:"address"`
}

type recipient struct {
	EmailAddress address `json:"emailAddress"`
}

type mailBody struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type outgoing struct {
	Subject      string      `json:"subject"`
	Body         mailBody    `json:"body"`
	ToRecipients []recipient `json:"toRecipients"`
}

// SendEmail sends a text email from the mailbox of the user. It takes no
// idempotency key: Microsoft Graph has none for an email.
func SendEmail(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
	to, _ := call.Params["to"].(string)
	subject, _ := call.Params["subject"].(string)
	body, _ := call.Params["body"].(string)
	email := outgoing{Subject: singleLine(subject), Body: mailBody{ContentType: "Text", Content: body}}
	for one := range strings.SplitSeq(to, ",") {
		one = strings.TrimSpace(one)
		if !recipientPattern.MatchString(one) {
			return nil, apperr.New(apperr.WorkflowInvalidParam, "The recipients are email addresses separated by commas.")
		}
		email.ToRecipients = append(email.ToRecipients, recipient{address{one}})
	}
	payload, err := json.Marshal(map[string]any{"message": email})
	if err != nil {
		return nil, fmt.Errorf("microsoft: encode the email: %w", err)
	}
	// Microsoft Graph accepts the email without an id, nor any body.
	if _, err := send(ctx, call, http.MethodPost, graphURL+"/me/sendMail", "application/json", payload, nil); err != nil {
		return nil, err
	}
	return map[string]any{}, nil
}
