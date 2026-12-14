package webServer

import (
	"context"
	"fmt"
	"jellyfin-lolesports-streams/internal/imageGenerator"
	"jellyfin-lolesports-streams/internal/types"
	"jellyfin-lolesports-streams/internal/xml"
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/labstack/echo/v5"
)

func (h *Handler) guideXMLHandler(c *echo.Context) error {
	channels := h.Store.GetAll()

	if len(channels) <= 0 {
		// INFO no channels therefore Program to generate
		return c.Blob(http.StatusOK, "text/xml", []byte(""))
	}

	guide, err := xml.GenerateGuide(channels, h.ChannelProvider)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	return c.Blob(http.StatusOK, "text/xml", guide)
}

func (h *Handler) m3uHandler(c *echo.Context) error {
	channels := h.Store.GetAll()

	m3u := xml.GenerateM3u(channels, h.Config.ApplicationUrl)

	return c.Blob(
		http.StatusOK,
		"audio/x-mpegurl",
		m3u,
	)
}

func (h *Handler) getStreamHandler(c *echo.Context) error {
	channel := c.Param("channel")

	channels := h.Store.GetAll()

	idx := slices.IndexFunc(channels, func(ch types.Channel) bool {
		return ch.ID == channel
	})

	if idx < 0 {
		return Fail(c, http.StatusBadRequest, fmt.Sprintf("No Channel Found with id %s", channel))
	}

	provider, err := h.ChannelProvider.GetProviderById(channels[idx].Provider)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	playlistUrl, err := provider.GetPlaylistUrl(channel)

	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	return c.Redirect(http.StatusFound, playlistUrl)
}

func (h *Handler) GetChannelsHandler(c *echo.Context) error {
	channels := h.Store.GetAll()

	return OK(c, channels)
}
func (h *Handler) GetChannelHandler(c *echo.Context) error {
	channelId := c.Param("id")

	channel, err := h.Store.GetByID(channelId)
	if err != nil {
		return Fail(c, http.StatusNotFound, err.Error())
	}

	return OK(c, channel)
}

func (h *Handler) CreateChannelHandler(c *echo.Context) error {
	var channel types.Channel
	err := c.Bind(&channel)
	if err != nil {
		return Fail(c, http.StatusBadRequest, err.Error())
	}
	err = h.Store.Add(channel)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	return OK(c, channel)
}
func (h *Handler) UpdateChannelHandler(c *echo.Context) error {
	var channel types.Channel
	err := c.Bind(&channel)
	if err != nil {
		return Fail(c, http.StatusBadRequest, err.Error())
	}
	err = h.Store.Update(channel)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	return OK(c, gin.H{})
}
func (h *Handler) DeleteChannelHandler(c *echo.Context) error {
	id := c.Param("id")

	err := h.Store.Delete(id)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}
	return OK(c, "")
}

func (h *Handler) getChannelProviders(c *echo.Context) error {
	providers := h.ChannelProvider.GetProviders()

	return OK(c, providers)
}
func (h *Handler) getTwitchChannel(c *echo.Context) error {
	channel := c.Param("login")
	twitchChannel, err := h.TwitchClient.GetTwitchChannel(context.Background(), channel)
	if err != nil {
		return Fail(c, http.StatusBadRequest, err.Error())
	}

	return OK(c, twitchChannel)
}

func (h *Handler) getLeaguesHandler(c *echo.Context) error {
	leagues, err := h.RiotClient.RequestAllLeagues()
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	return OK(c, leagues)
}

func (h *Handler) generateImage(c *echo.Context) error {
	matchId := c.Param("id")

	if h.Store.Events == nil {
		leagueChannels := h.Store.GetAll()

		if len(leagueChannels) <= 0 {
			return Fail(c, http.StatusBadRequest, "No Channels with Provider LoL-Esports were registered. Please Register channels first")
		}

		uniqueLeagueIds := make(map[string]struct{})

		for i := range leagueChannels {
			for _, league := range leagueChannels[i].Leagues {
				uniqueLeagueIds[league.Id] = struct{}{}
			}
		}

		leagueIds := slices.Sorted(maps.Keys(uniqueLeagueIds))

		events, err := h.RiotClient.RequestLeagueSchedule(leagueIds)
		if err != nil {
			return Fail(c, http.StatusInternalServerError, err.Error())
		}

		h.Store.Events = events
	}

	idx := slices.IndexFunc(h.Store.Events, func(event types.LeagueEvent) bool {
		return event.ID == matchId
	})

	if idx < 0 {
		return Fail(c, http.StatusBadRequest, "no Match Found with the provided Id")
	}

	event := h.Store.Events[idx]
	cacheKey := fmt.Sprintf("%s-%s", event.Teams[0].Code, event.Teams[1].Code)

	if image, ok := h.Cache.GetImageCache(cacheKey); ok {
		return c.Blob(http.StatusOK, "image/jpeg", image)
	}

	image, err := imageGenerator.GenerateVsImage(event.Teams, h.Assets)
	if err != nil {
		return Fail(c, http.StatusInternalServerError, err.Error())
	}

	h.Cache.SetImageCache(image, cacheKey)

	return c.Blob(http.StatusOK, "image/jpeg", image)
}
