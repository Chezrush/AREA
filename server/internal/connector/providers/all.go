// Package providers registers the providers of connector. Each one is a folder
// next to this file that holds its manifest and its handlers
// (HOWTOCONTRIBUTE.md).
package providers

import "github.com/Chezrush/AREA/server/internal/connector/catalog"

// All lists every provider of the product: adding one adds one line here.
func All() []catalog.Module {
	return []catalog.Module{}
}
