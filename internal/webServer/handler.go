package webServer

import (
	"fmt"
	"jellyfin-lolesports-streams/internal/imageGenerator"
	"jellyfin-lolesports-streams/internal/types"
	"jellyfin-lolesports-streams/internal/xml"
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

func (h *Handler) guideXMLHandler(c *gin.Context) {
	leagueChannels := h.Store.GetAll()

	if len(leagueChannels) <= 0 {
		// INFO no channels therefore no League Channels nor Program to generate
		c.Data(http.StatusOK, "text/xml", []byte(""))
		return
	}

	uniqueLeagueIds := make(map[string]struct{})

	for i := range leagueChannels {
		for _, league := range leagueChannels[i].Leagues {
			uniqueLeagueIds[league.Id] = struct{}{}
		}
	}

	leagueIds := slices.Sorted(maps.Keys(uniqueLeagueIds))

	if guide, ok := h.Cache.GetGuideCache(leagueChannels, h.Config.CacheTTL); ok {
		c.Data(http.StatusOK, "text/xml", guide)
		return
	}

	events, err := h.RiotClient.RequestLeagueSchedule(leagueIds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	h.Store.Events = events

	guide, err := xml.GenerateGuide(leagueChannels, h.ChannelProvider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	h.Cache.SetGuideCache(guide, leagueChannels)
	c.Data(http.StatusOK, "text/xml", guide)
}

func (h *Handler) m3uHandler(c *gin.Context) {
	channels := h.Store.GetAll()

	m3u := xml.GenerateM3u(channels, h.Config.ApplicationUrl)

	c.Data(
		http.StatusOK,
		"audio/x-mpegurl",
		m3u,
	)
}

func (h *Handler) getStreamHandler(c *gin.Context) {
	channel := c.Param("channel")

	channels := h.Store.GetAll()

	idx := slices.IndexFunc(channels, func(ch types.Channel) bool {
		return ch.ID == channel
	})

	if idx < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("No Channel Found with id %s", channel)})
		return
	}

	provider, err := h.ChannelProvider.GetProviderById(channels[idx].Provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	playlistUrl, err := provider.GetPlaylistUrl(channel)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.Redirect(http.StatusFound, playlistUrl)
}

func (h *Handler) GetChannelsHandler(c *gin.Context) {
	channels := h.Store.GetAll()

	OK(c, channels)
}
func (h *Handler) GetChannelHandler(c *gin.Context) {
	channelId := c.Param("id")

	channel, err := h.Store.GetByID(channelId)
	if err != nil {
		Fail(c, http.StatusNotFound, err.Error())
		return
	}

	OK(c, channel)
}

func (h *Handler) CreateChannelHandler(c *gin.Context) {
	var channel types.Channel
	err := c.ShouldBind(&channel)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Store.Add(channel)
	if err != nil {
		Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	OK(c, channel)
}
func (h *Handler) UpdateChannelHandler(c *gin.Context) {
	var channel types.Channel
	err := c.ShouldBind(&channel)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Store.Update(channel)
	if err != nil {
		Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	OK(c, gin.H{})
}
func (h *Handler) DeleteChannelHandler(c *gin.Context) {
	id := c.Param("id")

	err := h.Store.Delete(id)
	if err != nil {
		Fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	OK(c, gin.H{})
}

func (h *Handler) getLeaguesHandler(c *gin.Context) {
	leagues, err := h.RiotClient.RequestAllLeagues()
	if err != nil {
		Fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	OK(c, leagues)
}

func (h *Handler) generateImage(c *gin.Context) {
	matchId := c.Param("id")

	if h.Store.Events == nil {
		leagueChannels := h.Store.GetAll()

		if len(leagueChannels) <= 0 {
			// INFO no channels therefore no League Channels nor Program to generate
			return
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
			return
		}

		h.Store.Events = events
	}

	idx := slices.IndexFunc(h.Store.Events, func(event types.LeagueEvent) bool {
		return event.ID == matchId
	})

	if idx < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no Match Found with the provided Id"})
		return
	}

	event := h.Store.Events[idx]
	cacheKey := fmt.Sprintf("%s-%s", event.Teams[0].Code, event.Teams[1].Code)

	if image, ok := h.Cache.GetImageCache(cacheKey); ok {
		c.Data(http.StatusOK, "image/jpeg", image)
		return
	}

	image, err := imageGenerator.GenerateVsImage(event.Teams, h.Assets)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	h.Cache.SetImageCache(image, cacheKey)

	c.Data(http.StatusOK, "image/jpeg", image)
}
