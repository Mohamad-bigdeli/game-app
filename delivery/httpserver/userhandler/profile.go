package userhandler

import (
	"game-app/param"
	"game-app/pkg/claim"
	"game-app/pkg/httpmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h Handler) getProfileHandler(c echo.Context) error {

	cl := claim.GetClaimsFromEchoContext(c)

	result, svcErr := h.userService.GetProfile(c.Request().Context(), param.GetProfileRequest{UserID: cl.UserID})
	if svcErr != nil {
		code, message := httpmsg.Error(svcErr)
		return echo.NewHTTPError(code, message)
	}

	return c.JSON(http.StatusOK, result)
}
