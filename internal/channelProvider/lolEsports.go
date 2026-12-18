package channelProvider

import (
	"context"
	"fmt"
	"jellytv-bridge/internal/apis"
	"jellytv-bridge/internal/store"
	"jellytv-bridge/internal/types"
	"net/http"
	"time"
)

type LoLEsportsProvider struct {
	ApplicationUrl   string
	CacheTTL         time.Duration
	TwitchClient     *apis.TwitchClient
	LolEsportsClient *apis.LolEsportsClient
	Store            *store.Store
	Cache            *store.Cache
}

func NewLoLEsportsProvider(client *http.Client, config types.MainConfig, channelStore *store.Store) LoLEsportsProvider {
	LoLEsportsClient := apis.NewRiotClient(client, apis.LolEsportsConfig{
		BaseUrl: config.LolEsportsApiUrl,
		Secret:  config.LolEsportsSecret,
	})
	TwitchClient := apis.NewTwitchClient(client, apis.TwitchConfig{
		TwitchClientId: config.TwitchClientId,
		UserAgent:      config.TwitchUserAgent,
		Codecs:         []string{"h264", "h265", "av1"},
	})

	return LoLEsportsProvider{
		TwitchClient:     TwitchClient,
		LolEsportsClient: LoLEsportsClient,
		Store:            channelStore,
		ApplicationUrl:   config.ApplicationUrl,
		CacheTTL:         config.CacheTTL,
		Cache:            &store.Cache{},
	}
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

	entries, hit := l.Cache.GetGuideCache(leagueChannel, l.CacheTTL)
	if hit {
		return entries, nil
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
					URL:    fmt.Sprintf("%s/api/image/match/%s", l.ApplicationUrl, e.ID),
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

	l.Cache.SetGuideCache(programEntries, leagueChannel)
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
