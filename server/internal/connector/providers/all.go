// Package providers registers the providers of connector. Each one is a folder
// next to this file that holds its manifest and its handlers
// (HOWTOCONTRIBUTE.md).
package providers

import (
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
	"github.com/Chezrush/AREA/server/internal/connector/providers/spotify"
)

// All lists every provider of the product: adding one adds one line here.
func All() []catalog.Module {
	return []catalog.Module{
		{Manifest: discord.Manifest, Account: discord.Account, Secret: discord.Secret, Reactions: map[string]catalog.Execute{"send_message": discord.SendMessage}},
		{Manifest: spotify.Manifest, Account: spotify.Account, Actions: map[string]catalog.Poll{"saved_track": spotify.SavedTracks, "playing_track": spotify.PlayingTrack}, Reactions: map[string]catalog.Execute{"add_to_playlist": spotify.AddToPlaylist}},
	}
}
