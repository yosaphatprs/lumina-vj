package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/lumina-vj/lumina-vj/internal/adapters"
	"github.com/lumina-vj/lumina-vj/internal/fonts"
	"github.com/lumina-vj/lumina-vj/internal/hub"
	"github.com/lumina-vj/lumina-vj/internal/media"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func newServer(mediaDir string, fontsDir string) (*echo.Echo, *hub.Hub, *adapters.ProPresenterManager) {
	stateHub := hub.New()

	ppManager := adapters.NewProPresenterManager(
		func(text string) {
			stateHub.UpdateState(func(s *hub.LiveState) {
				s.LyricText = text
				s.LyricTriggerID++
			})
		},
		func(connected bool, errMsg string) {
			stateHub.UpdateState(func(s *hub.LiveState) {
				s.ProPresenterConnected = connected
				s.ProPresenterError = errMsg
				if !connected {
					s.ProPresenterSlideUUID = ""
					s.ProPresenterNextText = ""
				}
			})
		},
	)
	ppManager.SetSlideCallback(func(slide adapters.SlideStatus, resolvedLyric string) {
		stateHub.UpdateStateIf(func(s *hub.LiveState) bool {
			if s.LyricText == resolvedLyric && s.ProPresenterSlideUUID == slide.UUID && s.ProPresenterNextText == slide.NextText {
				return false
			}
			s.LyricText = resolvedLyric
			s.ProPresenterSlideUUID = slide.UUID
			s.ProPresenterNextText = slide.NextText
			s.LyricTriggerID++
			return true
		})
	})
	stateHub.SetOnPatch(func(s hub.LiveState) {
		ppManager.SetUseSlideNotesOverride(s.UseSlideNotesOverride)
	})

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
	}))

	// Static media streaming (mendukung HTTP Range untuk video looping)
	e.Static("/media", mediaDir)
	// Static offline fonts
	e.Static("/fonts", fontsDir)

	// WebSocket sinkronisasi real-time antar /controller dan /output
	e.GET("/ws", func(c echo.Context) error {
		conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
		if err != nil {
			return err
		}
		stateHub.ServeWS(conn)
		return nil
	})

	// REST API
	api := e.Group("/api")

	api.GET("/state", func(c echo.Context) error {
		return c.JSON(http.StatusOK, stateHub.State())
	})

	api.GET("/media", func(c echo.Context) error {
		items, err := media.Scan(mediaDir)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, items)
	})

	api.GET("/fonts", func(c echo.Context) error {
		items, err := fonts.Scan(fontsDir)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, items)
	})

	thumbGen := media.NewThumbGenerator(mediaDir)
	api.GET("/media/thumb", func(c echo.Context) error {
		filename := c.QueryParam("file")
		thumbPath, err := thumbGen.EnsureThumb(c.Request().Context(), filename)
		if err != nil {
			switch {
			case errors.Is(err, media.ErrInvalidMediaFile):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case os.IsNotExist(err):
				return c.JSON(http.StatusNotFound, map[string]string{"error": "media file not found"})
			case errors.Is(err, media.ErrFFmpegMissing):
				return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
			default:
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
		}
		c.Response().Header().Set("Cache-Control", "public, max-age=86400")
		return c.File(thumbPath)
	})

	api.GET("/propresenter/config", func(c echo.Context) error {
		return c.JSON(http.StatusOK, ppManager.Config())
	})

	api.POST("/propresenter/connect", func(c echo.Context) error {
		var cfg adapters.ProPresenterConfig
		if err := c.Bind(&cfg); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		}
		if cfg.UseSlideNotesOverride == nil {
			cur := stateHub.State().UseSlideNotesOverride
			cfg.UseSlideNotesOverride = &cur
		}
		ppManager.Connect(cfg)
		stateHub.UpdateState(func(s *hub.LiveState) {
			s.UseSlideNotesOverride = *cfg.UseSlideNotesOverride
		})
		return c.JSON(http.StatusOK, map[string]string{"status": "connecting"})
	})

	api.POST("/propresenter/test", func(c echo.Context) error {
		var req struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid payload"})
		}
		info, err := adapters.TestConnection(c.Request().Context(), req.Host, req.Port)
		if err != nil {
			return c.JSON(http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]any{"ok": true, "version": info})
	})

	api.POST("/propresenter/disconnect", func(c echo.Context) error {
		ppManager.Disconnect()
		return c.JSON(http.StatusOK, map[string]string{"status": "disconnected"})
	})

	// Frontend handler (dev stub atau embedded production build)
	registerFrontend(e)

	return e, stateHub, ppManager
}

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	mediaDir := flag.String("media", "./media", "Directory containing MP4/WebM background clips")
	fontsDir := flag.String("fonts", "./fonts", "Directory containing local .woff2/.ttf/.otf fonts")
	flag.Parse()

	if err := os.MkdirAll(*mediaDir, 0o755); err != nil {
		log.Fatalf("failed to ensure media dir: %v", err)
	}
	if err := os.MkdirAll(*fontsDir, 0o755); err != nil {
		log.Fatalf("failed to ensure fonts dir: %v", err)
	}

	e, _, _ := newServer(*mediaDir, *fontsDir)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Lumina VJ berjalan di http://localhost%s", addr)
	log.Printf("  -> Controller : http://localhost%s/controller", addr)
	log.Printf("  -> Output     : http://localhost%s/output", addr)
	log.Printf("  -> Media Dir  : %s", *mediaDir)
	log.Printf("  -> Fonts Dir  : %s", *fontsDir)

	if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
