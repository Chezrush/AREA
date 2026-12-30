package store

import (
	"context"
	"fmt"

	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

var _ portable.Listings = (*Store)(nil)

// Listings returns what the team decided for the templates of the Store, by slug.
// The table has at most one row per template of the repository.
func (s *Store) Listings(ctx context.Context) (map[string]portable.Listing, error) {
	rows, err := s.queries.ListTemplateListings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the template listings: %w", err)
	}
	listings := make(map[string]portable.Listing, len(rows))
	for _, row := range rows {
		listings[row.Slug] = portable.Listing{Published: row.Published, Featured: row.Featured}
	}
	return listings, nil
}
