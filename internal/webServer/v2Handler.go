package webServer

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) getChannelProviders(c *gin.Context) {
	providers := h.ChannelProvider.GetProviders()

	OK(c, providers)
}
func (h *Handler) getTwitchChannel(c *gin.Context) {
	channel := c.Param("login")
	twitchChannel, err := h.TwitchClient.GetTwitchChannel(c, channel)
	if err != nil {
		Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	OK(c, twitchChannel)
}
