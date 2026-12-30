package app

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
	"uuid"
)

// Check applies the rules of a save to a draft and stores nothing. It returns an
// InvalidGraphError with every rule that the draft breaks.
func (s *Service) Check(ctx context.Context, draft Draft) error {
	return s.check(ctx, Change{Name: &draft.Name, Description: &draft.Description}, draft.Graph)
}

// Created tells whether the user has already created a workflow with that key, so
// that a caller with checks of its own does not refuse a replay.
func (s *Service) Created(ctx context.Context, userID uuid.UUID, key string) (bool, error) {
	if key == "" || invalidKey(key) {
		return false, nil
	}
	switch _, err := s.store.Creation(ctx, userID, key); {
	case errors.Is(err, ErrNotFound):
		return false, nil
	case err != nil:
		return false, storeError(err)
	}
	return true, nil
}

// invalidKey refuses what the store cannot keep.
func invalidKey(key string) bool {
	return utf8.RuneCountInString(key) > maxKeyLength || strings.ContainsRune(key, 0)
}
