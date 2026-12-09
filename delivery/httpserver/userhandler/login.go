package userhandler

import (
	"game-app/param"
	"game-app/pkg/httpmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h Handler) loginHandler(c echo.Context) error {

	var dataSchema param.LoginRequest

	if err := c.Bind(&dataSchema); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	vErr := h.userValidator.ValidateLoginRequest(dataSchema)
	if vErr != nil {
		code, message := httpmsg.Error(vErr)
		return echo.NewHTTPError(code, message)
	}

	result, svcErr := h.userService.Login(dataSchema)
	if svcErr != nil {
		code, message := httpmsg.Error(svcErr)
		return echo.NewHTTPError(code, message)
	}

	return c.JSON(http.StatusOK, result)
}
