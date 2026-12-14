package xml

import (
	"encoding/xml"
	"fmt"
	"jellyfin-lolesports-streams/internal/channelProvider"
	"jellyfin-lolesports-streams/internal/types"
	"strings"
)

const xmlTVTimeLayout = "20060102150405 -0700"

type providerLookup interface {
	GetProviderById(string) (channelProvider.Provider, error)
}

type xmlProgram struct {
	XMLName xml.Name `xml:"programme"`
	Channel string   `xml:"channel,attr"`
	Start   string   `xml:"start,attr"`
	Stop    string   `xml:"stop,attr,omitempty"`

	Title       string     `xml:"title"`
	SubTitle    string     `xml:"sub-title"`
	Description string     `xml:"desc"`
	Category    string     `xml:"category"`
	Icon        *xmlIcon   `xml:"icon"`
	Images      []xmlImage `xml:"image,omitempty"`
}
type xmlChannel struct {
	XMLName     xml.Name `xml:"channel"`
	ChannelId   string   `xml:"id,attr,omitempty"`
	DisplayName string   `xml:"display-name"`
	Icon        *xmlIcon `xml:"icon"`
}

type xmlIcon struct {
	XMLName xml.Name `xml:"icon"`
	Src     string   `xml:"src,attr"`
}
type xmlImage struct {
	Type   string `xml:"type,attr"`
	Size   int    `xml:"size,attr,omitempty"`
	Orient string `xml:"orient,attr,omitempty"`
	URL    string `xml:",chardata"`
}
type xmlTV struct {
	XMLName   xml.Name     `xml:"tv"`
	Channel   []xmlChannel `xml:"channel"`
	Programme []xmlProgram `xml:"programme"`
}

func GenerateM3u(channels []types.Channel, applicationUrl string) []byte {
	builder := strings.Builder{}

	builder.WriteString("#EXTM3U\n")

	for _, channel := range channels {
		extInf := fmt.Sprintf("#EXTINF:-1 tvg-id=\"%s\" tvg-logo=\"%s\" group-title=\"%s\",%s\n", channel.ID, channel.IconUrl, channel.Provider, channel.Name)
		builder.WriteString(extInf)
		streamUrl := fmt.Sprintf("%s/tv/stream/%s\n", applicationUrl, channel.ID)
		builder.WriteString(streamUrl)
	}

	return []byte(builder.String())
}

func GenerateGuide(availableChannels []types.Channel, channelProvider providerLookup) ([]byte, error) {
	var programme []xmlProgram
	var channels []xmlChannel

	for _, ch := range availableChannels {
		channel := xmlChannel{
			ChannelId:   ch.ID,
			DisplayName: ch.Name,
			Icon: &xmlIcon{
				Src: ch.IconUrl,
			},
		}
		channels = append(channels, channel)

		provider, err := channelProvider.GetProviderById(ch.Provider)
		if err != nil {
			return nil, err
		}

		events, err := provider.GetEvents(ch.ID)
		if err != nil {
			return nil, err
		}

		for _, e := range events {
			program := xmlProgram{
				XMLName:     xml.Name{},
				Channel:     e.Channel,
				Start:       e.Start.Format(xmlTVTimeLayout),
				Stop:        e.Stop.Format(xmlTVTimeLayout),
				Title:       e.Title,
				SubTitle:    e.SubTitle,
				Description: e.Description,
				Category:    e.Category,
				Icon: &xmlIcon{
					Src: e.IconURL,
				},
			}

			for _, i := range e.Images {
				program.Images = append(program.Images, xmlImage{
					Type:   i.Type,
					Size:   i.Size,
					Orient: i.Orient,
					URL:    i.URL,
				})
			}

			programme = append(programme, program)
		}
	}

	tv := xmlTV{
		Programme: programme,
		Channel:   channels,
	}

	data, err := xml.MarshalIndent(tv, "", "\t")
	if err != nil {
		return nil, err
	}

	return data, err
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
