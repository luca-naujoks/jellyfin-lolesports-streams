package webServer

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"jellyfin-lolesports-streams/internal/apis"
	"jellyfin-lolesports-streams/internal/channelProvider"
	"jellyfin-lolesports-streams/internal/store"
	"jellyfin-lolesports-streams/internal/types"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	*http.Server
}

type RouterConfig struct {
	ApplicationUrl string
	CacheTTL       time.Duration
	DevMode        bool
}

type Handler struct {
	RiotClient      *apis.LolEsportsClient
	TwitchClient    *apis.TwitchClient
	ChannelProvider *channelProvider.ChannelProvider
	Store           *store.Store
	Cache           store.Cache
	Config          RouterConfig
	Assets          embed.FS
}

type Response struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorInfo `json:"error,omitempty"`
}

type ErrorInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
	return
}

func Fail(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
	return
}

func (s *Server) Run(c chan<- error) {
	err := s.Server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		c <- err
	}
}

func (s *Server) ShutdownHttpServer() {
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Server.Shutdown(ctx); err != nil {
		log.Println("Server Shutdown:", err)
	}
	log.Println("Server exiting")
}

func NewHandler(httpClient *http.Client, config types.MainConfig, sqlStore *store.Store, channelProvider *channelProvider.ChannelProvider, assets embed.FS) *Handler {
	return &Handler{
		RiotClient: apis.NewRiotClient(httpClient, apis.LolEsportsConfig{
			BaseUrl: config.LolEsportsApiUrl,
			Secret:  config.LolEsportsSecret,
		}),
		TwitchClient: apis.NewTwitchClient(httpClient, apis.TwitchConfig{
			TwitchClientId: config.TwitchClientId,
			UserAgent:      config.TwitchUserAgent,
			Codecs:         []string{"h264", "h265", "av1"},
		}),
		ChannelProvider: channelProvider,
		Store:           sqlStore,
		Config: RouterConfig{
			ApplicationUrl: config.ApplicationUrl,
			CacheTTL:       config.CacheTTL,
		},
		Assets: assets,
	}
}

func NewRouter(handler *Handler, webInterface embed.FS) *Server {
	if !handler.Config.DevMode {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	assetsFS, err := fs.Sub(handler.Assets, "assets")
	if err != nil {
		panic(err)
	}

	webFS, err := fs.Sub(webInterface, "web-app/dist/client")
	if err != nil {
		panic(err)
	}

	api := r.Group("/api")
	{
		api.GET("/leagues", handler.getLeaguesHandler)

		api.GET("/channel-provider", handler.getChannelProviders)
		api.GET("/twitch/channels/:login", handler.getTwitchChannel)

		api.GET("/channels", handler.GetChannelsHandler)
		api.GET("/channels/:id", handler.GetChannelHandler)
		api.POST("/channels", handler.CreateChannelHandler)
		api.PUT("/channels/:id", handler.UpdateChannelHandler)
		api.DELETE("/channels/:id", handler.DeleteChannelHandler)
		api.GET("/matches/:id/image", handler.generateImage)
	}

	tv := r.Group("/tv")
	{
		tv.GET("/channels.m3u", handler.m3uHandler)
		tv.GET("/guide.xml", handler.guideXMLHandler)
		tv.GET("/stream/:channel", handler.getStreamHandler)
	}

	r.StaticFS("/static", http.FS(assetsFS))

	registerEmbeddedRoutes(r, webFS)

	srv := &Server{
		Server: &http.Server{
			Addr:    ":80",
			Handler: r.Handler(),
		},
	}

	return srv
}
