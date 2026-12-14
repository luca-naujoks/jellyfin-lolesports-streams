package channelProvider

import (
	"context"
	"fmt"
	"jellyfin-lolesports-streams/internal/apis"
	"jellyfin-lolesports-streams/internal/store"
	"jellyfin-lolesports-streams/internal/types"
	"net/http"
	"time"
)

type TwitchProvider struct {
	ApplicationUrl string
	TwitchClient   *apis.TwitchClient
	Store          *store.Store
}

func NewTwitchProvider(client *http.Client, config types.MainConfig, store *store.Store) TwitchProvider {
	TwitchClient := apis.NewTwitchClient(client, apis.TwitchConfig{
		TwitchClientId: config.TwitchClientId,
		UserAgent:      config.TwitchUserAgent,
		Codecs:         []string{"h264", "h265", "av1"},
	})

	return TwitchProvider{TwitchClient: TwitchClient, Store: store, ApplicationUrl: config.ApplicationUrl}
}

func (t TwitchProvider) GetPlaylistUrl(channel string) (string, error) {
	playlist, err := t.TwitchClient.GetTwitchStreamPlaylist(context.Background(), channel)
	if err != nil {
		return "", err
	}

	return playlist, nil
}

func (t TwitchProvider) GetEvents(channel string) ([]types.ProgramEntry, error) {
	var programEntries []types.ProgramEntry

	twitchChannel, err := t.TwitchClient.GetTwitchChannel(context.Background(), channel)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	program := types.ProgramEntry{
		Channel:     channel,
		Start:       start,
		Stop:        start.AddDate(0, 0, 1),
		Title:       fmt.Sprintf("%s´s Live Channel", twitchChannel.DisplayName),
		SubTitle:    twitchChannel.Description,
		Description: "This Stream will be only available once the Person behind it is actually live",
		Category:    "Twitch Live TV",
		IconURL:     twitchChannel.ProfileImageURL,
		Images: []types.ProgramImage{
			{
				Type:   "backdrop",
				Size:   3,
				Orient: "L",
				URL:    twitchChannel.OfflineImageURL,
			}, {
				Type:   "still",
				Size:   3,
				Orient: "L",
				URL:    twitchChannel.OfflineImageURL,
			},
		},
	}

	programEntries = append(programEntries, program)

	return programEntries, nil
}
