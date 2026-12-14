package channelProvider

import (
	"errors"
	"fmt"
	"jellyfin-lolesports-streams/internal/store"
	"jellyfin-lolesports-streams/internal/types"
	"net/http"
)

type Provider interface {
	GetPlaylistUrl(channel string) (string, error)
	GetEvents(channel string) ([]types.ProgramEntry, error)
}

type ChannelProvider struct{}

var providers = map[string]Provider{}

func InitChannelProvider(config types.MainConfig, store *store.Store) (*ChannelProvider, error) {
	httpClient := http.DefaultClient

	// Register Providers to provider map
	providers["LoL-Esports"] = NewLoLEsportsProvider(httpClient, config, store)
	providers["Twitch-Live"] = NewTwitchProvider(httpClient, config, store)

	return &ChannelProvider{}, nil
}

func (p ChannelProvider) GetProviderById(prov string) (Provider, error) {
	provider, ok := providers[prov]
	if !ok {
		return nil, errors.New(fmt.Sprintf("Provider with id: %s was not found", prov))
	}

	return provider, nil
}

func (p ChannelProvider) GetProviders() []string {
	providerList := make([]string, 0, len(providers))
	for key := range providers {
		providerList = append(providerList, key)
	}

	return providerList
}
