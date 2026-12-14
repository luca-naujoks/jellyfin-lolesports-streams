package webServer

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"jellyfin-lolesports-streams/internal/apis"
	"jellyfin-lolesports-streams/internal/channelProvider"
	"jellyfin-lolesports-streams/internal/store"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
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

func OK(c *echo.Context, data any) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

func Fail(c *echo.Context, code int, message string) error {
	return c.JSON(code, Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

func Log(uri string, status int, method string, latency time.Duration) string {
	current := time.Now().Format(time.DateTime)
	return fmt.Sprintf("[Echo] %s | %v | %s | %s '%s'", current, status, latency, method, uri)
}

func (s *Server) Run(c chan<- error) {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	config := echo.StartConfig{
		Address:         ":80",
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: 20 * time.Second,
	}

	err := config.Start(ctx, s.Handler)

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

func NewRouter(handler *Handler, webInterface embed.FS) *Server {
	e := echo.New()

	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:      true,
		LogStatus:   true,
		HandleError: true,
		LogMethod:   true,
		LogLatency:  true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			fmt.Println(Log(v.URI, v.Status, v.Method, v.Latency))
			return nil
		},
	}))
	e.Use(middleware.Secure())
	e.Use(middleware.BodyLimit(10 << 20))

	assetsFS, err := fs.Sub(handler.Assets, "assets")
	if err != nil {
		panic(err)
	}

	webFS, err := fs.Sub(webInterface, "web-app/dist/client")
	if err != nil {
		panic(err)
	}

	api := e.Group("/api")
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

	tv := e.Group("/tv")
	{
		tv.GET("/channels.m3u", handler.m3uHandler)
		tv.GET("/guide.xml", handler.guideXMLHandler)
		tv.GET("/stream/:channel", handler.getStreamHandler)
	}

	e.StaticFS("/static", assetsFS)
	e.StaticFS("/", echo.MustSubFS(webFS, "web-app/dist"))

	srv := &Server{
		Server: &http.Server{
			Addr:    ":80",
			Handler: e,
		},
	}

	return srv
}
