package types

import (
	"time"
)

type LeagueEvent struct {
	ID        string
	League    string
	Stage     string
	StartTime time.Time
	State     string
	Teams     []Team
	BestOf    int
}

type Team struct {
	Name  string `json:"name"`
	Code  string `json:"code"`
	Image string `json:"image"`
}

type Channel struct {
	ID       string   `json:"id"`       // Required
	Name     string   `json:"name"`     // Required
	Provider string   `json:"provider"` // Required --> Twitch Live / LoLEsports
	Leagues  []League `json:"leagues"`  // only present for LoLEsports Provider
	Language string   `json:"language"`
	IconUrl  string   `json:"icon_url"`
}

type League struct {
	Id       string `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Region   string `json:"region"`
	ImageUrl string `json:"image"`
}

type MainConfig struct {
	DevMode bool
	// Router Configuration
	ApplicationUrl string
	CacheTTL       time.Duration

	// Twitch Configuration
	TwitchClientId  string
	TwitchUserAgent string

	LolEsportsSecret string
	LolEsportsApiUrl string
}

type ProgramEntry struct {
	Channel string
	Start   time.Time
	Stop    time.Time

	Title       string
	SubTitle    string
	Description string
	Category    string
	IconURL     string
	Images      []ProgramImage
}

type ProgramImage struct {
	Type   string
	Size   int
	Orient string
	URL    string
}
