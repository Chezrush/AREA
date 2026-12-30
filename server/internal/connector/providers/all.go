// Package providers registers the providers of connector.
package providers

import (
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/discord"
	"github.com/Chezrush/AREA/server/internal/connector/providers/github"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/connector/providers/spotify"
	"github.com/Chezrush/AREA/server/internal/connector/providers/text"
	"github.com/Chezrush/AREA/server/internal/connector/providers/twitch"
)

// All lists every provider of the product.
func All() []catalog.Module {
	return []catalog.Module{
		{Manifest: discord.Manifest, Account: discord.Account, Secret: discord.Secret, Revoke: discord.Revoke, Reactions: map[string]catalog.Execute{"send_message": discord.SendMessage}},
		{
			Manifest: github.Manifest, Account: github.Account, Revoke: github.Revoke,
			Actions: map[string]catalog.Poll{
				"new_commit":       github.NewCommit,
				"new_issue":        github.NewIssue,
				"new_pull_request": github.NewPullRequest,
				"new_release":      github.NewRelease,
			},
			Reactions: map[string]catalog.Execute{
				"add_label":     github.AddLabel,
				"comment_issue": github.CommentIssue,
				"create_issue":  github.CreateIssue,
			},
			Options: map[string]catalog.ListOptions{"github.repositories": github.Repositories, "github.labels": github.Labels},
		},
		{
			Manifest: google.Manifest, Account: google.Account, Revoke: google.Revoke,
			Actions: map[string]catalog.Poll{
				"event_starting": google.EventStarting,
				"new_email":      google.NewEmail,
				"new_file":       google.NewFile,
			},
			Reactions: map[string]catalog.Execute{
				"append_row":   google.AppendRow,
				"create_event": google.CreateEvent,
				"send_email":   google.SendEmail,
			},
			Options: map[string]catalog.ListOptions{"google.mail_labels": google.MailLabels},
		},
		{Manifest: microsoft.Manifest, Account: microsoft.Account, Actions: map[string]catalog.Poll{"new_email": microsoft.NewEmail, "event_starting": microsoft.EventStarting}, Reactions: map[string]catalog.Execute{"send_email": microsoft.SendEmail, "create_event": microsoft.CreateEvent, "save_file": microsoft.SaveFile}},
		{Manifest: spotify.Manifest, Account: spotify.Account, Actions: map[string]catalog.Poll{"saved_track": spotify.SavedTracks, "playing_track": spotify.PlayingTrack}, Reactions: map[string]catalog.Execute{"add_to_playlist": spotify.AddToPlaylist}},
		{Manifest: text.Manifest, Reactions: map[string]catalog.Execute{"compose": text.Compose}},
		{Manifest: twitch.Manifest, Account: twitch.Account, Actions: map[string]catalog.Poll{"stream_online": twitch.StreamOnline, "new_follower": twitch.NewFollower}, Reactions: map[string]catalog.Execute{"send_chat_message": twitch.SendChatMessage, "update_channel": twitch.UpdateChannel}},
	}
}
