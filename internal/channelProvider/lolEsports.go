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

type LoLEsportsProvider struct {
	ApplicationUrl   string
	TwitchClient     *apis.TwitchClient
	LolEsportsClient *apis.LolEsportsClient
	Store            *store.Store
}

func NewLoLEsportsProvider(client *http.Client, config types.MainConfig, store *store.Store) LoLEsportsProvider {
	LoLEsportsClient := apis.NewRiotClient(client, apis.LolEsportsConfig{
		BaseUrl: config.LolEsportsApiUrl,
		Secret:  config.LolEsportsSecret,
	})
	TwitchClient := apis.NewTwitchClient(client, apis.TwitchConfig{
		TwitchClientId: config.TwitchClientId,
		UserAgent:      config.TwitchUserAgent,
		Codecs:         []string{"h264", "h265", "av1"},
	})

	return LoLEsportsProvider{TwitchClient: TwitchClient, LolEsportsClient: LoLEsportsClient, Store: store, ApplicationUrl: config.ApplicationUrl}
}

func (l LoLEsportsProvider) GetPlaylistUrl(channel string) (string, error) {
	playlist, err := l.TwitchClient.GetTwitchStreamPlaylist(context.Background(), channel)
	if err != nil {
		return "", err
	}

	return playlist, nil
}

func (l LoLEsportsProvider) GetEvents(channel string) ([]types.ProgramEntry, error) {
	var programEntries []types.ProgramEntry
	leagueChannel, err := l.Store.GetByID(channel)
	if err != nil {
		return nil, err
	}

	leagueIds := make([]string, 0, len(leagueChannel.Leagues))

	if len(leagueChannel.Leagues) <= 0 {
		return nil, nil
	}

	for _, lc := range leagueChannel.Leagues {
		leagueIds = append(leagueIds, lc.Id)
	}

	events, err := l.LolEsportsClient.RequestLeagueSchedule(leagueIds)
	if err != nil {
		return nil, err
	}

	for _, e := range events {
		program := types.ProgramEntry{
			Channel:     channel,
			Start:       e.StartTime,
			Stop:        e.StartTime.Add(time.Duration(e.BestOf) * time.Hour),
			Title:       fmt.Sprintf("%s vs %s - %s", e.Teams[0].Code, e.Teams[1].Code, channel),
			SubTitle:    fmt.Sprintf("%s - %s - Best of %v", e.League, e.Stage, e.BestOf),
			Description: generateDescription(e),
			Category:    "League of Legends",
			IconURL:     fmt.Sprintf("%s/api/image/match/%s", l.ApplicationUrl, e.ID),
			Images: []types.ProgramImage{
				{
					Type:   "backdrop",
					Size:   3,
					Orient: "L",
					URL:    fmt.Sprintf("%s/api/assets/594917.jpg", l.ApplicationUrl),
				}, {
					Type:   "still",
					Size:   3,
					Orient: "L",
					URL:    fmt.Sprintf("%s/api/image/match/%s", l.ApplicationUrl, e.ID),
				},
			},
		}

		programEntries = append(programEntries, program)
	}

	return programEntries, nil
}

func generateDescription(event types.LeagueEvent) string {
	var matchType string

	league := event.League
	if league == "" {
		league = "League of Legends"
	}

	switch event.BestOf {
	case 1:
		matchType = "single-game match"
	case 3:
		matchType = "Best-of-3 series"
	case 5:
		matchType = "Best-of-5 series"
	}

	return fmt.Sprintf(
		"Watch %s face off %s at %s - %s in a %s",
		event.Teams[0].Name,
		event.Teams[1].Name,
		event.League,
		event.Stage,
		matchType,
	)
}
