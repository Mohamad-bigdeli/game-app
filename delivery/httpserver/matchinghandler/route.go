package matchinghandler

import (
	"game-app/delivery/httpserver/middleware"

	"github.com/labstack/echo/v4"
)

func (h Handler) SetRoutes(e *echo.Echo) {
	matchingGroup := e.Group("/matching")

	matchingGroup.POST("/add-to-waiting-list", h.addToWaitingList, middleware.Auth(h.authService, h.authConfig),
		middleware.UpsertPresence(h.presenceSvc))
}
