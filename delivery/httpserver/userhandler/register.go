package userhandler

import (
	"game-app/param"
	"game-app/pkg/httpmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h Handler) registerUserHandler(c echo.Context) error {
	var dataSchema param.RegisterRequest

	if err := c.Bind(&dataSchema); err != nil {

		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	vErr := h.userValidator.ValidateRegisterRequest(dataSchema)
	if vErr != nil {
		code, message := httpmsg.Error(vErr)
		return echo.NewHTTPError(code, message)
	}

	result, err := h.userService.Register(dataSchema)
	if err != nil {
		code, message := httpmsg.Error(err)
		return echo.NewHTTPError(code, message)
	}

	return c.JSON(http.StatusCreated, result)
}
