package catalog_test

import (
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

const spotify = `
id: spotify
manifest_version: 1
name: { en: Spotify, fr: Spotify }
description: { en: Music, fr: Musique }
category: music
display: { mark: Sp, color: pistache }
permissions:
  - { scope: user-read-currently-playing, description: { en: See the track that is playing, fr: Voir le titre en cours } }
auth:
  type: oauth2
  authorize_url: https://accounts.spotify.com/authorize
  token_url: https://accounts.spotify.com/api/token
  pkce: true
  scopes: [user-read-currently-playing]
  client_id_env: SPOTIFY_CLIENT_ID
  client_secret_env: SPOTIFY_CLIENT_SECRET
actions:
  - id: track_played_by_artist
    description: { en: "I play a track by an artist", fr: "Je lance un titre d'un artiste" }
    detection: poll
    interval: { default: 60s, min: 30s }
    params:
      type: object
      required: [artist_name]
      properties:
        artist_name: { type: string, label: { en: Artist, fr: Artiste }, minLength: 1 }
    outputs: { track_name: string, played_at: datetime }
reactions:
  - id: add_track_to_playlist
    description: { en: Add a track, fr: Ajouter un titre }
    side_effect: true
    idempotency: none
    params: { type: object, properties: {} }
    outputs: { snapshot_id: string }
`

const clock = `
id: clock
manifest_version: 1
name: { en: Clock, fr: Horloge }
category: organization
display: { mark: Ck, color: orgeat }
auth: { type: none }
reactions:
  - id: now
    description: { en: Read the time, fr: Lire l'heure }
    side_effect: false
    params: { type: object }
`

func build(t *testing.T, manifests ...string) (*connectorv1.GetCatalogResponse, error) {
	t.Helper()
	modules := make([]catalog.Module, len(manifests))
	for i, m := range manifests {
		modules[i] = catalog.Module{Manifest: []byte(m)}
	}
	return catalog.Build(modules)
}

func mustBuild(t *testing.T, manifests ...string) *connectorv1.GetCatalogResponse {
	t.Helper()
	response, err := build(t, manifests...)
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func TestBuildPublishesWhatTheManifestsDeclare(t *testing.T) {
	response := mustBuild(t, spotify, clock)
	if response.GetSchemaVersion() != 1 || len(response.GetCatalogVersion()) != 64 {
		t.Fatalf("versions: %d, %q", response.GetSchemaVersion(), response.GetCatalogVersion())
	}
	providers := response.GetProviders()
	if len(providers) != 2 || providers[0].GetId() != "clock" || providers[1].GetId() != "spotify" {
		t.Fatalf("providers not ordered by id: %v", providers)
	}
	if providers[0].GetAuthType() != connectorv1.AuthType_AUTH_TYPE_NONE ||
		providers[1].GetAuthType() != connectorv1.AuthType_AUTH_TYPE_OAUTH2 {
		t.Errorf("auth types: %v", providers)
	}
	if effect := providers[0].GetReactions()[0].GetEffect(); effect != connectorv1.Effect_EFFECT_READ_ONLY {
		t.Errorf("effect of a read: %v", effect)
	}
	if properties := providers[0].GetReactions()[0].GetParamsSchema().AsMap()["properties"]; properties == nil {
		t.Error("a component without parameter has no properties object")
	}
	if providers[1].GetCategory() != "music" || providers[1].GetDisplay().GetMark() != "Sp" || providers[1].GetDisplay().GetColor() != "pistache" {
		t.Errorf("presentation: %v", providers[1])
	}
	if permissions := providers[1].GetPermissions(); len(permissions) != 1 || permissions[0].GetScope() != "user-read-currently-playing" ||
		permissions[0].GetDescription().GetEn() != "See the track that is playing" || permissions[0].GetDescription().GetFr() != "Voir le titre en cours" {
		t.Errorf("permissions: %v", permissions)
	}
	action := providers[1].GetActions()[0]
	if action.GetDetection() != connectorv1.Detection_DETECTION_POLL ||
		action.GetDefaultPollInterval().AsDuration() != time.Minute ||
		action.GetMinPollInterval().AsDuration() != 30*time.Second {
		t.Errorf("detection: %v", action)
	}
	if action.GetOutputs()["played_at"] != connectorv1.OutputType_OUTPUT_TYPE_DATETIME {
		t.Errorf("outputs: %v", action.GetOutputs())
	}
	artist := action.GetParamsSchema().AsMap()["properties"].(map[string]any)["artist_name"].(map[string]any)
	if artist["type"] != "string" || artist["minLength"] != float64(1) || artist["label"].(map[string]any)["fr"] != "Artiste" {
		t.Errorf("parameter: %v", artist)
	}
	if effect := providers[1].GetReactions()[0].GetEffect(); effect != connectorv1.Effect_EFFECT_NOT_IDEMPOTENT {
		t.Errorf("effect of a write the provider cannot deduplicate: %v", effect)
	}
}

// workflow reads the flag in the schema, to leave the value out of an exported file.
func TestBuildMarksAPersonalParameter(t *testing.T) {
	marked := strings.Replace(spotify, "minLength: 1", "minLength: 1, personal: true", 1)
	for manifest, want := range map[string]any{spotify: nil, marked: true} {
		properties := mustBuild(t, manifest).GetProviders()[0].GetActions()[0].GetParamsSchema().AsMap()["properties"]
		if got := properties.(map[string]any)["artist_name"].(map[string]any)["personal"]; got != want {
			t.Errorf("personal = %v, want %v", got, want)
		}
	}
}

func TestBuildWithoutProvider(t *testing.T) {
	response := mustBuild(t)
	if len(response.GetProviders()) != 0 || response.GetCatalogVersion() == "" {
		t.Fatalf("empty catalogue: %v", response)
	}
}

func TestCatalogVersionFollowsTheContent(t *testing.T) {
	version := func(manifests ...string) string { return mustBuild(t, manifests...).GetCatalogVersion() }
	first := mustBuild(t, spotify, clock)
	if !proto.Equal(first, mustBuild(t, clock, spotify)) {
		t.Error("the order of the registration changes the catalogue")
	}
	if version(spotify) == version(spotify, clock) {
		t.Error("adding a provider keeps the version")
	}
	if version(clock) == version(strings.Replace(clock, "Horloge", "Pendule", 1)) {
		t.Error("changing a name keeps the version")
	}
}

func TestBuildRefusesAnInvalidManifest(t *testing.T) {
	tests := map[string]struct{ manifest, from, to, want string }{
		"unknown key":             {spotify, "pkce: true", "pcke: true", "pcke"},
		"two documents":           {clock, "id: clock", "id: other\n---\nid: clock", "more than one document"},
		"provider id":             {clock, "id: clock", "id: Clock", "does not match"},
		"manifest version":        {clock, "manifest_version: 1", "manifest_version: 2", "manifest_version"},
		"missing language":        {clock, "en: Clock, ", "", "en and fr"},
		"no category":             {clock, "category: organization\n", "", "category"},
		"unknown category":        {clock, "category: organization", "category: organisms", "category"},
		"long mark":               {clock, "mark: Ck", "mark: Clk", "mark"},
		"unknown color":           {clock, "color: orgeat", "color: blue", "color"},
		"scope without wording":   {spotify, "scopes: [user-read-currently-playing]", "scopes: [user-read-currently-playing, user-library-read]", `"user-library-read" has no description`},
		"wording of no scope":     {spotify, "{ scope: user-read-currently-playing", "{ scope: user-library-read", "does not ask for"},
		"wording in one language": {spotify, "en: See the track that is playing, ", "", "both en and fr"},
		"empty provider":          {clock, clock[strings.Index(clock, "reactions:"):], "reactions: []\n", "no action and no reaction"},
		"auth type":               {clock, "type: none", "type: basic", "neither oauth2 nor none"},
		"key with no auth":        {clock, "type: none", "type: none, pkce: true", "no other key"},
		"plain http":              {spotify, "https://accounts.spotify.com/authorize", "http://accounts.spotify.com/authorize", "https"},
		"secret in the manifest":  {spotify, "SPOTIFY_CLIENT_SECRET", "abc-123", "environment variables"},
		"detection":               {spotify, "detection: poll", "detection: pull", "detection"},
		"interval below min":      {spotify, "default: 60s", "default: 10s", "min <= default"},
		"interval without unit":   {spotify, "default: 60s", "default: 60", "read the manifest"},
		"pushed with interval":    {spotify, "detection: poll", "detection: push", "no interval"},
		"side effect unsaid":      {clock, "side_effect: false", "outputs: {}", "side_effect"},
		"idempotency of a read":   {clock, "side_effect: false", "side_effect: false\n    idempotency: none", "only for a reaction"},
		"idempotency unsaid":      {clock, "side_effect: false", "side_effect: true", "native or none"},
		"no params":               {clock, "params: { type: object }", "outputs: {}", "params"},
		"unknown required":        {spotify, "required: [artist_name]", "required: [album]", "album"},
		"parameter type":          {spotify, "type: string, label", "type: array, label", "not string"},
		"parameter without label": {spotify, "label: { en: Artist, fr: Artiste }, ", "", "label"},
		"keyword of another type": {spotify, "minLength: 1", "minimum: 1", "for numbers"},
		"broken pattern":          {spotify, "minLength: 1", "pattern: \"(\"", "pattern"},
		"length out of range":     {spotify, "minLength: 1", "minLength: 9223372036854775807", "between 0 and"},
		"number out of range":     {spotify, "type: string, label: { en: Artist, fr: Artiste }, minLength: 1", "type: integer, label: { en: Artist, fr: Artiste }, maximum: 1e30", "minimum and maximum"},
		"output type":             {spotify, "played_at: datetime", "played_at: date", "unknown type"},
		"output name":             {spotify, "track_name: string", "trackName: string", "does not match"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			broken := strings.Replace(tt.manifest, tt.from, tt.to, 1)
			if broken == tt.manifest {
				t.Fatalf("%q is not in the manifest", tt.from)
			}
			if _, err := build(t, broken); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %v, want one with %q", err, tt.want)
			}
		})
	}
}

func TestBuildRefusesADuplicate(t *testing.T) {
	if _, err := build(t, clock, clock); err == nil || !strings.Contains(err.Error(), "registered twice") {
		t.Errorf("same provider twice: %v", err)
	}
	reaction := clock[strings.Index(clock, "  - id: now"):]
	if _, err := build(t, clock+reaction); err == nil || !strings.Contains(err.Error(), "declared twice") {
		t.Errorf("same reaction twice: %v", err)
	}
}
