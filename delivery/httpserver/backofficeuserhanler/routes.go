package backofficeuserhanler

import (
	"game-app/delivery/httpserver/middleware"
	"game-app/entity"

	"github.com/labstack/echo/v4"
)

func (h Handler) SetRoutes(e *echo.Echo) {
	backOfficeUserGroup := e.Group("/back-office/users")

	backOfficeUserGroup.GET("/", h.ListAllUsers, middleware.Auth(h.authService, h.authConfig),
		middleware.AccessCheck(h.authorizationService, entity.UserListPermission))
}
