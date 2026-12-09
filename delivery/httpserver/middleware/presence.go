package middleware

import (
	"game-app/param"
	"game-app/pkg/claim"
	"game-app/pkg/errmsg"
	"game-app/service/presenceservice"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

func UpsertPresence(service presenceservice.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := claim.GetClaimsFromEchoContext(c)
			_, err := service.UpsertPresence(c.Request().Context(), param.UpsertPresenceRequest{
				UserID:    claims.UserID,
				TimeStamp: time.Now().UnixMicro()})
			if err != nil {
				// TODO : log the unexpected error
				// TODO : we can log the error and go the next step
				return c.JSON(http.StatusInternalServerError, echo.Map{
					"message": errmsg.ErrMessageSomthingIsWrong,
				})
			}

			return next(c)
		}
	}
}
