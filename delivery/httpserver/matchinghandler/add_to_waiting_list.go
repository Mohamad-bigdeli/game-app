package matchinghandler

import (
	"game-app/param"
	"game-app/pkg/claim"
	"game-app/pkg/httpmsg"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h Handler) addToWaitingList(c echo.Context) error {
	claims := claim.GetClaimsFromEchoContext(c)

	var req param.AddToWaitingListRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	req.UserID = claims.UserID

	if vErr := h.matchingValidator.ValidateAddToWaitingListRequest(req); vErr != nil {
		code, msg := httpmsg.Error(vErr)
		return echo.NewHTTPError(code, msg)
	}
	
	resp, err := h.matchingSvc.AddToWaitingList(req)
	if err != nil {
		code, msg := httpmsg.Error(err)
		return echo.NewHTTPError(code, msg)
	}

	return c.JSON(http.StatusOK, resp)
}
