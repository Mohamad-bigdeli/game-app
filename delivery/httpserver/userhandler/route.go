package userhandler

import (
	"game-app/delivery/httpserver/middleware"

	"github.com/labstack/echo/v4"
)

func (h Handler) SetRoutes(e *echo.Echo) {
	userGroup := e.Group("/users")

	userGroup.POST("/register", h.registerUserHandler)
	userGroup.POST("/login", h.loginHandler)
	userGroup.GET("/me", h.getProfileHandler, middleware.Auth(h.authService, h.authConfig))
}
