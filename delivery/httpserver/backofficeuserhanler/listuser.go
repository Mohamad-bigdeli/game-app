package backofficeuserhanler

import (
	"game-app/pkg/httpmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h Handler) ListAllUsers(c echo.Context) error {
	list, err := h.backOfficeUserService.ListAllUsers()
	if err != nil {
		msg, code := httpmsg.Error(err)
		return echo.NewHTTPError(msg, code)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"list": list,
	})
}
