//go:build !embed

package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func registerFrontend(e *echo.Echo) {
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Lumina VJ Backend running in DEV mode. Open Vite frontend at http://localhost:5173/controller")
	})
}
