//go:build embed

package main

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

//go:embed all:frontend/dist
var embeddedFrontend embed.FS

func registerFrontend(e *echo.Echo) {
	distFS, err := fs.Sub(embeddedFrontend, "frontend/dist")
	if err != nil {
		e.Logger.Fatal(err)
	}

	fileServer := http.FileServer(http.FS(distFS))

	e.GET("/*", func(c echo.Context) error {
		reqPath := c.Request().URL.Path
		if strings.HasPrefix(reqPath, "/api/") || strings.HasPrefix(reqPath, "/ws") || strings.HasPrefix(reqPath, "/media/") {
			return echo.ErrNotFound
		}

		cleanPath := strings.TrimPrefix(reqPath, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		if _, err := fs.Stat(distFS, cleanPath); err != nil {
			// SPA fallback ke index.html untuk /controller & /output
			indexBytes, readErr := fs.ReadFile(distFS, "index.html")
			if readErr != nil {
				return echo.ErrNotFound
			}
			return c.HTMLBlob(http.StatusOK, indexBytes)
		}

		fileServer.ServeHTTP(c.Response(), c.Request())
		return nil
	})
}
