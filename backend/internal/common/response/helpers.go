package response

import (
	"furni/internal/constants"
	errConstant "furni/internal/constants/error"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InternalServerError(c *gin.Context) {
	HTTPResponse(ParamHTTPResponse{
		Code:      http.StatusInternalServerError,
		Err:       errConstant.ErrInternalServerError,
		CodeError: constants.CodeInternalError,
		Gin:       c,
	})
}
