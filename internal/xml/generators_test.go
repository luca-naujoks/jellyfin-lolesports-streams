package xml

import (
	"bytes"
	"fmt"
	"jellyfin-lolesports-streams/internal/types"
	"os"
	"testing"
	"time"
)

func TestGenerateM3u(t *testing.T) {
	baseUrl := "https://jellybridge.de/tv/stream/"
	channels := []types.Channel{
		{
			ID:       "riotgames",
			Name:     "Riot Games",
			Leagues:  nil,
			Language: "en",
			IconUrl:  "https://placeholder.com",
		}, {
			ID:       "caedrel",
			Name:     "Caedrel",
			Leagues:  nil,
			Language: "en",
			IconUrl:  "https://placeholder.com",
		},
	}

	expected, err := os.ReadFile("../../testdata/channels.m3u")
	if err != nil {
		t.Fatal(err)
	}

	result := GenerateM3u(channels, baseUrl)

	if !bytes.Equal(bytes.TrimSpace(expected), bytes.TrimSpace(result)) {
		fmt.Println(expected)
		fmt.Println(result)

		t.Errorf("Generated M3u channel List does not match the expected Result")
	}
}

func TestGenerateDescription(t *testing.T) {
	events := []types.LeagueEvent{
		{
			ID:        "123",
			League:    "worlds",
			Stage:     "Swiss",
			StartTime: time.Now(),
			Teams: []types.Team{
				{
					Name: "Team 1",
				}, {
					Name: "Team 2",
				},
			},
			BestOf: 3,
		}, {
			ID:        "123",
			League:    "worlds",
			Stage:     "Quarterfinals",
			StartTime: time.Now(),
			Teams: []types.Team{
				{
					Name: "Team 1",
				}, {
					Name: "Team 2",
				},
			},
			BestOf: 5,
		}, {
			ID:        "123",
			League:    "lck",
			Stage:     "Summer Split",
			StartTime: time.Now(),
			Teams: []types.Team{
				{
					Name: "Team 1",
				}, {
					Name: "Team 2",
				},
			},
			BestOf: 1,
		},
	}
	expectedResults := []string{
		"Watch Team 1 face off Team 2 at worlds - Swiss in a Best-of-3 series",
		"Watch Team 1 face off Team 2 at worlds - Quarterfinals in a Best-of-5 series",
		"Watch Team 1 face off Team 2 at lck - Summer Split in a single-game match",
	}

	for i := range events {
		desc := generateDescription(events[i])
		if desc != expectedResults[i] {
			t.Errorf("%v did not match the expected Result: %s, expected: %s", i, desc, expectedResults[i])
		}
	}
}
