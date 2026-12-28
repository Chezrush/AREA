package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"slices"
	"time"

	"go.yaml.in/yaml/v3"
)

// manifestVersion is the only manifest format this package reads (ADR 0015).
const manifestVersion = 1

// The bounds of a parameter travel as JSON numbers: beyond these, a length no
// longer fits the integers that read it and a value is silently rounded.
const (
	maxLength = math.MaxInt32
	maxNumber = 1 << 53
)

var (
	// idPattern is the CatalogId of the API contract; parameter names and
	// published keys follow it too.
	idPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	envPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
)

type text struct {
	En string `yaml:"en" json:"en"`
	Fr string `yaml:"fr" json:"fr"`
}

type manifest struct {
	ID          string  `yaml:"id"`
	Version     int     `yaml:"manifest_version"`
	Name        text    `yaml:"name"`
	Description *text   `yaml:"description"`
	Category    string  `yaml:"category"`
	Display     display `yaml:"display"`
	Auth        auth    `yaml:"auth"`
	// Permissions puts the scopes of Auth into words.
	Permissions []permission `yaml:"permissions"`
	// OptionSources are the lists of choices that parameters can take.
	OptionSources []optionSource `yaml:"option_sources"`
	Actions       []action       `yaml:"actions"`
	Reactions     []reaction     `yaml:"reactions"`
}

type auth struct {
	Type            string            `yaml:"type"`
	AuthorizeURL    string            `yaml:"authorize_url"`
	TokenURL        string            `yaml:"token_url"`
	PKCE            bool              `yaml:"pkce"`
	Scopes          []string          `yaml:"scopes"`
	AuthorizeParams map[string]string `yaml:"authorize_params"`
	// ClientAuth is how the token endpoint takes the client credentials: header
	// (the default) or body.
	ClientAuth      string `yaml:"client_auth"`
	ClientIDEnv     string `yaml:"client_id_env"`
	ClientSecretEnv string `yaml:"client_secret_env"`
}

// flowParams are the parameters of the authorization URL that the flow sets: a
// manifest cannot override them.
var flowParams = []string{"client_id", "redirect_uri", "response_type", "scope", "state", "code_challenge", "code_challenge_method"}

type action struct {
	ID          string            `yaml:"id"`
	Description text              `yaml:"description"`
	Detection   string            `yaml:"detection"`
	Interval    *interval         `yaml:"interval"`
	Params      *params           `yaml:"params"`
	Outputs     map[string]string `yaml:"outputs"`
}

type interval struct {
	Default time.Duration `yaml:"default"`
	Min     time.Duration `yaml:"min"`
}

type reaction struct {
	ID          string            `yaml:"id"`
	Description text              `yaml:"description"`
	SideEffect  *bool             `yaml:"side_effect"`
	Idempotency string            `yaml:"idempotency"`
	Params      *params           `yaml:"params"`
	Outputs     map[string]string `yaml:"outputs"`
}

// params is the JSON Schema of the parameters of a component, limited to the
// keywords of the API contract.
type params struct {
	Type       string           `yaml:"type" json:"type"`
	Required   []string         `yaml:"required" json:"required,omitempty"`
	Properties map[string]param `yaml:"properties" json:"properties"`
}

type param struct {
	Type      string   `yaml:"type" json:"type"`
	Label     *text    `yaml:"label" json:"label"`
	Enum      []string `yaml:"enum" json:"enum,omitempty"`
	Format    string   `yaml:"format" json:"format,omitempty"`
	MinLength *int     `yaml:"minLength" json:"minLength,omitempty"`
	MaxLength *int     `yaml:"maxLength" json:"maxLength,omitempty"`
	Minimum   *float64 `yaml:"minimum" json:"minimum,omitempty"`
	Maximum   *float64 `yaml:"maximum" json:"maximum,omitempty"`
	Pattern   string   `yaml:"pattern" json:"pattern,omitempty"`
	// Personal marks a value that is secret or only makes sense for the account of
	// its author: workflow leaves it out of an exported file.
	Personal bool `yaml:"personal" json:"personal,omitempty"`
	// Options is not a keyword of JSON Schema: a value is not checked against it.
	Options *paramOptions `yaml:"options" json:"options,omitempty"`
}

// parse reads one manifest. A key it does not know is an error, so that a typo
// does not silently drop a declaration.
func parse(content []byte) (manifest, error) {
	var m manifest
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&m); err != nil {
		return manifest{}, fmt.Errorf("read the manifest: %w", err)
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return manifest{}, errors.New("read the manifest: it holds more than one document")
	}
	return m, m.validate()
}

func (m manifest) validate() error {
	switch {
	case !idPattern.MatchString(m.ID):
		return fmt.Errorf("id %q does not match %s", m.ID, idPattern)
	case m.Version != manifestVersion:
		return fmt.Errorf("manifest_version is %d, only %d is read", m.Version, manifestVersion)
	case !m.Name.complete():
		return errors.New("name needs both en and fr")
	case m.Description != nil && !m.Description.complete():
		return errors.New("description needs both en and fr")
	case len(m.Actions)+len(m.Reactions) == 0:
		return errors.New("it declares no action and no reaction")
	}
	if err := m.Auth.validate(); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if err := m.validatePresentation(); err != nil {
		return err
	}
	if err := m.validateOptionSources(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, a := range m.Actions {
		if err := unique(seen, a.ID, a.validate()); err != nil {
			return fmt.Errorf("action %q: %w", a.ID, err)
		}
		if err := m.validateOptions(a.Params); err != nil {
			return fmt.Errorf("action %q: %w", a.ID, err)
		}
	}
	clear(seen)
	for _, r := range m.Reactions {
		if err := unique(seen, r.ID, r.validate()); err != nil {
			return fmt.Errorf("reaction %q: %w", r.ID, err)
		}
		if err := m.validateOptions(r.Params); err != nil {
			return fmt.Errorf("reaction %q: %w", r.ID, err)
		}
	}
	return nil
}

func unique(seen map[string]bool, id string, err error) error {
	if err == nil && seen[id] {
		err = errors.New("the id is declared twice")
	}
	seen[id] = true
	return err
}

func (t text) complete() bool { return t.En != "" && t.Fr != "" }

func (a auth) validate() error {
	switch a.Type {
	case "none":
		if a.AuthorizeURL != "" || a.TokenURL != "" || a.PKCE || len(a.Scopes) > 0 || len(a.AuthorizeParams) > 0 || a.ClientAuth != "" || a.ClientIDEnv != "" || a.ClientSecretEnv != "" {
			return errors.New("type none takes no other key")
		}
	case "oauth2":
		for key, value := range map[string]string{"authorize_url": a.AuthorizeURL, "token_url": a.TokenURL} {
			if u, err := url.Parse(value); err != nil || u.Scheme != "https" || u.Host == "" {
				return fmt.Errorf("%s must be an https URL", key)
			}
		}
		if !envPattern.MatchString(a.ClientIDEnv) || !envPattern.MatchString(a.ClientSecretEnv) {
			return errors.New("client_id_env and client_secret_env must name environment variables")
		}
		if a.ClientAuth != "" && a.ClientAuth != "header" && a.ClientAuth != "body" {
			return fmt.Errorf("client_auth %q is not header or body", a.ClientAuth)
		}
		for name := range a.AuthorizeParams {
			if slices.Contains(flowParams, name) {
				return fmt.Errorf("authorize_params: %q is set by the flow", name)
			}
		}
	default:
		return fmt.Errorf("type %q is neither oauth2 nor none", a.Type)
	}
	return nil
}

func (a action) validate() error {
	if err := validateComponent(a.ID, a.Description, a.Params, a.Outputs); err != nil {
		return err
	}
	switch a.Detection {
	case "poll", "both":
		if a.Interval == nil || a.Interval.Min <= 0 || a.Interval.Default < a.Interval.Min {
			return errors.New("a polled action needs an interval with 0 < min <= default")
		}
	case "push":
		if a.Interval != nil {
			return errors.New("a pushed action has no interval")
		}
	default:
		return fmt.Errorf("detection %q is not poll, push or both", a.Detection)
	}
	return nil
}

func (r reaction) validate() error {
	if err := validateComponent(r.ID, r.Description, r.Params, r.Outputs); err != nil {
		return err
	}
	switch {
	case r.SideEffect == nil:
		return errors.New("side_effect is missing")
	case !*r.SideEffect && r.Idempotency != "":
		return errors.New("idempotency is only for a reaction with a side effect")
	case *r.SideEffect && r.Idempotency != "native" && r.Idempotency != "none":
		return fmt.Errorf("idempotency %q is not native or none", r.Idempotency)
	}
	return nil
}

func validateComponent(id string, description text, p *params, outputs map[string]string) error {
	switch {
	case !idPattern.MatchString(id):
		return fmt.Errorf("the id does not match %s", idPattern)
	case !description.complete():
		return errors.New("description needs both en and fr")
	case p == nil || p.Type != "object":
		return errors.New("params must be a schema of type object")
	}
	for i, name := range p.Required {
		if _, declared := p.Properties[name]; !declared || slices.Contains(p.Required[:i], name) {
			return fmt.Errorf("required %q is not a property or is listed twice", name)
		}
	}
	for name, property := range p.Properties {
		if !idPattern.MatchString(name) {
			return fmt.Errorf("parameter %q does not match %s", name, idPattern)
		}
		if err := property.validate(); err != nil {
			return fmt.Errorf("parameter %q: %w", name, err)
		}
	}
	for key, kind := range outputs {
		if !idPattern.MatchString(key) {
			return fmt.Errorf("output %q does not match %s", key, idPattern)
		}
		if _, known := outputTypes[kind]; !known {
			return fmt.Errorf("output %q has the unknown type %q", key, kind)
		}
	}
	return nil
}

func (p param) validate() error {
	isString := p.Type == "string"
	isNumber := p.Type == "integer" || p.Type == "number"
	switch {
	case !isString && !isNumber && p.Type != "boolean":
		return fmt.Errorf("type %q is not string, integer, number or boolean", p.Type)
	case p.Label == nil || !p.Label.complete():
		return errors.New("label needs both en and fr")
	case !isString && (p.Enum != nil || p.Format != "" || p.MinLength != nil || p.MaxLength != nil || p.Pattern != ""):
		return errors.New("enum, format, minLength, maxLength and pattern are for strings")
	case !isNumber && (p.Minimum != nil || p.Maximum != nil):
		return errors.New("minimum and maximum are for numbers")
	case p.Enum != nil && len(p.Enum) == 0:
		return errors.New("enum is empty")
	case !validLength(p.MinLength) || !validLength(p.MaxLength):
		return fmt.Errorf("minLength and maxLength are between 0 and %d", maxLength)
	case !exact(p.Minimum) || !exact(p.Maximum):
		return fmt.Errorf("minimum and maximum are between -%d and %d", int64(maxNumber), int64(maxNumber))
	case p.MinLength != nil && p.MaxLength != nil && *p.MinLength > *p.MaxLength:
		return errors.New("minLength is above maxLength")
	case p.Minimum != nil && p.Maximum != nil && *p.Minimum > *p.Maximum:
		return errors.New("minimum is above maximum")
	}
	// Clients run the pattern too, so it must at least be one that the server reads.
	if _, err := regexp.Compile(p.Pattern); err != nil {
		return fmt.Errorf("pattern: %w", err)
	}
	return nil
}

func validLength(n *int) bool { return n == nil || (*n >= 0 && *n <= maxLength) }

func exact(n *float64) bool { return n == nil || math.Abs(*n) <= maxNumber }
