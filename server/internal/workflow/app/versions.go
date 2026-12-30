package app

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// VersionSummary is a version without its graph.
type VersionSummary struct {
	ID        uuid.UUID
	Number    int32
	Nodes     int32
	CreatedAt time.Time
}

// ListVersions returns a page of the versions of a workflow, newest first, and
// the cursor of the next one, empty on the last page.
func (s *Service) ListVersions(ctx context.Context, userID, id uuid.UUID, limit int, cursor string) ([]VersionSummary, string, error) {
	limit, err := pageSize(limit)
	if err != nil {
		return nil, "", err
	}
	before, err := parseVersionCursor(cursor)
	if err != nil {
		return nil, "", apperr.Wrap(apperr.RequestInvalid, err, "The cursor is unreadable.")
	}
	// One more than asked tells whether another page follows.
	page, err := s.store.ListVersions(ctx, userID, id, before, limit+1)
	if err != nil {
		return nil, "", storeError(err)
	}
	if len(page) == 0 {
		// A workflow always has a version: either the cursor is at the end, or there is no workflow.
		_, err := s.Get(ctx, userID, id)
		return nil, "", err
	}
	if len(page) <= limit {
		return page, "", nil
	}
	page = page[:limit]
	return page, formatVersionCursor(page[limit-1].Number), nil
}

// VersionByNumber returns a version of a workflow of the user.
func (s *Service) VersionByNumber(ctx context.Context, userID, id uuid.UUID, number int32) (Version, error) {
	v, err := s.store.VersionByNumber(ctx, userID, id, number)
	if errors.Is(err, ErrNotFound) {
		if _, err := s.Get(ctx, userID, id); err != nil {
			return Version{}, err
		}
		return Version{}, apperr.New(apperr.WorkflowVersionNotFound, "The workflow has no such version.")
	}
	if err != nil {
		return Version{}, storeError(err)
	}
	return v, nil
}

// RestoreVersion saves the graph of an earlier version as the next one. It is
// checked again: the catalogue may have changed since.
func (s *Service) RestoreVersion(ctx context.Context, userID, id uuid.UUID, number int32) (Workflow, error) {
	v, err := s.VersionByNumber(ctx, userID, id, number)
	if err != nil {
		return Workflow{}, err
	}
	return s.Update(ctx, userID, id, Change{}, v.Graph)
}

// A cursor of versions is the number of the last one.
const versionCursorBytes = 4

func formatVersionCursor(number int32) string {
	return base64.RawURLEncoding.EncodeToString(binary.BigEndian.AppendUint32(nil, uint32(number))) //nolint:gosec // G115: a version number is positive
}

func parseVersionCursor(cursor string) (*int32, error) {
	if cursor == "" {
		return nil, nil //nolint:nilnil // no cursor is the first page
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(b) != versionCursorBytes {
		return nil, errors.New("not a cursor of this list")
	}
	number := int32(binary.BigEndian.Uint32(b)) //nolint:gosec // G115: the sign is checked next
	if number < 1 {
		return nil, errors.New("not a cursor of this list")
	}
	return &number, nil
}
