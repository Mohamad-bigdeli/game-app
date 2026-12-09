package httpmsg

import (
	"game-app/pkg/richerror"
	"net/http"
)

func Error(err error) (code int, message string) {
	switch err.(type) {
	case richerror.RichError:
		re := err.(richerror.RichError)
		code := MapKindToHttpStatus(re.Kind())
		message := re.Message()
		if code >= 500 {
			message = "internal server error"
		}
		return code, message
	default:
		return http.StatusBadRequest, err.Error()
	}
}

func MapKindToHttpStatus(k richerror.Kind) (httpStatus int) {
	switch k {
	case richerror.KindInvalid:
		return http.StatusUnprocessableEntity
	case richerror.KindNotFound:
		return http.StatusNotFound
	case richerror.KindForbidden:
		return http.StatusForbidden
	case richerror.KindUnexpected:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
