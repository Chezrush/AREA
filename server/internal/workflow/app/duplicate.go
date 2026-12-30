package app

import (
	"context"
	"unicode/utf8"
	"uuid"
)

// copySuffix ends the name of a copy.
const copySuffix = " (copy)"

// Duplicate creates a disabled copy of a workflow, from its current graph. With
// a key, repeating the call returns the first copy as it is now.
func (s *Service) Duplicate(ctx context.Context, userID, id uuid.UUID, key string) (Workflow, error) {
	// The request is the identifier alone: the workflow may change before a repetition.
	return s.createOnce(ctx, userID, key, []byte("duplicate:"+id.String()),
		func() (Draft, error) {
			source, err := s.Get(ctx, userID, id)
			if err != nil {
				return Draft{}, err
			}
			return Draft{Name: copyName(source.Name), Description: source.Description, Enabled: new(false), Graph: source.Graph}, nil
		},
		func(_ Creation, current *Workflow) (Workflow, error) {
			if current == nil {
				return Workflow{}, storeError(ErrNotFound)
			}
			return *current, nil
		})
}

// copyName shortens name when the suffix would make it too long.
func copyName(name string) string {
	if room := maxNameLength - utf8.RuneCountInString(copySuffix); utf8.RuneCountInString(name) > room {
		name = string([]rune(name)[:room])
	}
	return name + copySuffix
}
