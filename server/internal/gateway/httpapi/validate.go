package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Listing every error of a body takes up to 400 times its size in memory, so only a workflow graph, and a text typed by the user, may be large.
const (
	maxBodyBytes      = 16 << 10
	maxGraphBodyBytes = 1 << 20
	// 10,000 characters, most of them escaped.
	maxReviewBodyBytes = 64 << 10
)

// maxLargeValidations bounds the large bodies validated at once, and largeValidationWait the time one waits for its turn.
const (
	maxLargeValidations = 4
	largeValidationWait = 2 * time.Second
)

func bodyLimit(operation *openapi3.Operation) int64 {
	switch operation.OperationID {
	case "createWorkflow", "updateWorkflow", "importWorkflow", "installTemplate":
		return maxGraphBodyBytes
	case "approveReview":
		return maxReviewBodyBytes
	}
	return maxBodyBytes
}

// validationSlots holds one element per request with a large body, until it is answered: decoding it costs as much as validating it.
type validationSlots chan struct{}

func (s validationSlots) acquire(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, largeValidationWait)
	defer cancel()
	select {
	case s <- struct{}{}:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait to validate a large body: %w", ctx.Err())
	}
}

func (s validationSlots) release() { <-s }

// maxFieldErrors bounds the entries of one 422.
const maxFieldErrors = 20

// requestFormats checks the formats of the contract that kin-openapi ignores by
// default. An address is only checked for its shape, so that a 422 names it
// with the other invalid fields; identity has the exact rule.
var requestFormats = openapi3.WithStringFormatValidators(map[string]openapi3.StringFormatValidator{
	"email": openapi3.NewRegexpFormatValidator(`^[^@\s]+@[^@\s]+$`),
	"uuid":  openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForUUIDOfRFC9562),
})

// routeOperation is the operation of the contract that the router chose for r.
// The pattern is "POST /v1/auth/login", generated from the same document.
func routeOperation(doc *openapi3.T, r *http.Request) (method, path string, item *openapi3.PathItem, operation *openapi3.Operation) {
	method, path, _ = strings.Cut(r.Pattern, " ")
	item = doc.Paths.Value(path)
	return method, path, item, item.GetOperation(method)
}

// requestValidator returns the middleware that refuses a request which does not
// match the operation of the contract that the router chose for it.
func requestValidator(doc *openapi3.T, slots validationSlots, refuse func(http.ResponseWriter, *http.Request, error)) MiddlewareFunc {
	options := openapi3filter.Options{
		MultiError:              true,
		SkipSettingDefaults:     true,
		SchemaValidationOptions: []openapi3.SchemaValidationOption{requestFormats},
		// The authenticator has checked the session.
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			method, path, item, operation := routeOperation(doc, r)
			params := map[string]string{}
			for _, declared := range []openapi3.Parameters{item.Parameters, operation.Parameters} {
				for _, p := range declared {
					if p.Value.In == openapi3.ParameterInPath {
						params[p.Value.Name] = r.PathValue(p.Value.Name)
					}
				}
			}
			limit := bodyLimit(operation)
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
			if err != nil {
				refuse(w, r, apperr.New(apperr.RequestInvalid, fmt.Sprintf("The request body cannot be read or is larger than %d KiB.", limit>>10)))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			if len(body) > maxBodyBytes {
				if err := slots.acquire(r.Context()); err != nil {
					refuse(w, r, err)
					return
				}
				defer slots.release()
			}
			err = validate(r.Context(), body, &openapi3filter.RequestValidationInput{
				Request:    r,
				PathParams: params,
				Route:      &routers.Route{Spec: doc, Path: path, PathItem: item, Method: method, Operation: operation},
				Options:    &options,
			})
			if err != nil {
				refuse(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// validate checks a request whose body has been read. Only the first error of a large one is looked for.
func validate(ctx context.Context, body []byte, input *openapi3filter.RequestValidationInput) error {
	if len(body) > maxBodyBytes {
		firstOnly := *input.Options
		firstOnly.MultiError = false
		input.Options = &firstOnly
	}
	// The validator and the handler both stop at the first JSON value.
	if input.Route.Operation.RequestBody != nil && len(body) > 0 && !json.Valid(body) {
		return apperr.New(apperr.RequestInvalid, "The request body is not valid JSON.")
	}
	if err := openapi3filter.ValidateRequest(ctx, input); err != nil {
		return refusal(err)
	}
	return nil
}

// refusal turns the error of the validator into the one of the contract: a
// request that cannot be read is a 400, a body that breaks its schema a 422.
// The text of the validator quotes what was sent, a password included, so none
// of it reaches the client.
func refusal(err error) error {
	var failures openapi3.MultiError
	if !errors.As(err, &failures) {
		failures = openapi3.MultiError{err}
	}
	var fields []apperr.Field
	for _, failure := range failures {
		var request *openapi3filter.RequestError
		if !errors.As(failure, &request) {
			return err
		}
		if p := request.Parameter; p != nil {
			return apperr.New(apperr.RequestInvalid, fmt.Sprintf("The %s parameter %s is invalid.", p.In, p.Name))
		}
		missing := true
		for e := range schemaErrors(request.Err) {
			missing = false
			f := fieldError(e)
			known := func(other apperr.Field) bool { return other.Pointer == f.Pointer }
			if !slices.ContainsFunc(fields, known) {
				fields = append(fields, f)
			}
			if len(fields) == maxFieldErrors {
				return apperr.Invalid(fields...)
			}
		}
		if missing {
			return apperr.New(apperr.RequestInvalid, "The request body is missing.")
		}
	}
	return apperr.Invalid(fields...)
}

// schemaErrors lists the schema errors of a tree of errors.
func schemaErrors(err error) iter.Seq[*openapi3.SchemaError] {
	return func(yield func(*openapi3.SchemaError) bool) { walkSchemaErrors(err, yield) }
}

// walkSchemaErrors returns false once yield does.
func walkSchemaErrors(err error, yield func(*openapi3.SchemaError) bool) bool {
	switch e := err.(type) { //nolint:errorlint // errors.As on a MultiError gives only its first match
	case *openapi3.SchemaError:
		return yield(e)
	case openapi3.MultiError:
		for _, inner := range e {
			if !walkSchemaErrors(inner, yield) {
				return false
			}
		}
	}
	return true
}

var pointerEscaper = strings.NewReplacer("~", "~0", "/", "~1")

func fieldError(e *openapi3.SchemaError) apperr.Field {
	path := e.JSONPointer()
	// The validator names a property that is not allowed in its reason only.
	if e.SchemaField == "properties" {
		quoted := strings.TrimSuffix(strings.TrimPrefix(e.Reason, "property "), " is unsupported")
		if name, err := strconv.Unquote(quoted); err == nil {
			path = append(path, name)
		}
	}
	field := apperr.Field{Code: apperr.ValidationInvalid, Message: "The value is not allowed."}
	for _, segment := range path {
		field.Pointer += "/" + pointerEscaper.Replace(segment)
	}
	switch {
	case e.SchemaField == "required", e.SchemaField == "minProperties", e.Value == "" && e.SchemaField != "type":
		field.Code, field.Message = apperr.ValidationRequired, "The value is required."
	case e.SchemaField == "minLength", e.SchemaField == "minItems":
		field.Code, field.Message = apperr.ValidationTooShort, "The value is too short."
	case e.SchemaField == "maxLength", e.SchemaField == "maxItems":
		field.Code, field.Message = apperr.ValidationTooLong, "The value is too long."
	case e.SchemaField == "format", e.SchemaField == "pattern":
		field.Code, field.Message = apperr.ValidationFormat, "The value does not have the expected format."
	}
	return field
}
