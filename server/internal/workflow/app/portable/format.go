// Package portable moves workflows between users: it writes a workflow as a file
// that holds no account of its author.
//
// The format is described in docs/en/server/area-file-format.md.
package portable

import (
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

const (
	// formatName tells a workflow file from any other JSON.
	formatName = "area.workflow"
	// formatVersion is the version written.
	formatVersion = 1
	// digestAlgorithm is the only one of version 1.
	digestAlgorithm = "sha256"
	// integrityField is what the digest leaves out: it holds the digest.
	integrityField = "integrity"
)

// document is the content of a file, version 1.
type document struct {
	Format        string `json:"format"`
	FormatVersion int    `json:"formatVersion"`
	Name          string `json:"name"`
	Description   string `json:"description,omitzero"`
	Graph         graph  `json:"graph"`
	// Settings are the parameters that the file leaves to whoever imports it.
	Settings  []setting  `json:"settings,omitempty"`
	Integrity *integrity `json:"integrity,omitzero"`
}

// setting names a parameter of a node.
type setting struct {
	NodeID string `json:"nodeId"`
	Param  string `json:"param"`
}

type integrity struct {
	Algorithm string `json:"algorithm"`
	Digest    string `json:"digest"`
}

// encode writes doc with its digest. The same document gives the same bytes.
func encode(doc document) ([]byte, error) {
	doc.Format, doc.FormatVersion, doc.Integrity = formatName, formatVersion, nil
	bare, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("encode a workflow file: %w", err)
	}
	sum, err := digest(bare)
	if err != nil {
		return nil, err
	}
	doc.Integrity = &integrity{Algorithm: digestAlgorithm, Digest: sum}
	content, err := json.Marshal(doc, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return nil, fmt.Errorf("encode a workflow file: %w", err)
	}
	return append(content, '\n'), nil
}

// digest is the SHA-256 of a file without its integrity field, in the canonical
// form of RFC 8785: neither the spaces nor the order of the fields change it.
func digest(content []byte) (string, error) {
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(content, &fields); err != nil {
		return "", fmt.Errorf("read a workflow file: %w", err)
	}
	delete(fields, integrityField)
	bare, err := json.Marshal(fields)
	if err != nil {
		return "", fmt.Errorf("encode a workflow file: %w", err)
	}
	canonical := jsontext.Value(bare)
	if err := canonical.Canonicalize(); err != nil {
		return "", fmt.Errorf("canonicalize a workflow file: %w", err)
	}
	return hex.EncodeToString(crypto.Digest(canonical)), nil
}
