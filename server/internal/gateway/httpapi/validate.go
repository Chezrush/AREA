package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// maxBodyBytes bounds a request body, which the validation holds in memory.
const maxBodyBytes = 1 << 20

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
func requestValidator(doc *openapi3.T) MiddlewareFunc {
	options := &openapi3filter.Options{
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
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
			if err != nil {
				apperr.WriteProblem(w, r, apperr.New(apperr.RequestInvalid, "The request body cannot be read or is larger than 1 MiB."))
				return
			}
			// The validator and the handler both stop at the first JSON value.
			if operation.RequestBody != nil && len(body) > 0 && !json.Valid(body) {
				apperr.WriteProblem(w, r, apperr.New(apperr.RequestInvalid, "The request body is not valid JSON."))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			err = openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
				Request:    r,
				PathParams: params,
				Route:      &routers.Route{Spec: doc, Path: path, PathItem: item, Method: method, Operation: operation},
				Options:    options,
			})
			if err != nil {
				apperr.WriteProblem(w, r, refusal(err))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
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
		broken := schemaErrors(request.Err)
		if len(broken) == 0 {
			return apperr.New(apperr.RequestInvalid, "The request body is missing.")
		}
		for _, e := range broken {
			f := fieldError(e)
			known := func(other apperr.Field) bool { return other.Pointer == f.Pointer }
			if len(fields) < maxFieldErrors && !slices.ContainsFunc(fields, known) {
				fields = append(fields, f)
			}
		}
	}
	return apperr.Invalid(fields...)
}

// schemaErrors lists the schema errors of a tree of errors.
func schemaErrors(err error) []*openapi3.SchemaError {
	switch e := err.(type) { //nolint:errorlint // errors.As on a MultiError gives only its first match
	case *openapi3.SchemaError:
		return []*openapi3.SchemaError{e}
	case openapi3.MultiError:
		var all []*openapi3.SchemaError
		for _, inner := range e {
			all = append(all, schemaErrors(inner)...)
		}
		return all
	}
	return nil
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
	case e.SchemaField == "required", e.Value == "" && e.SchemaField != "type":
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
