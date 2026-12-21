package response

import (
	errWrap "furni/internal/common/error"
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

func BadRequest(c *gin.Context) {
	HTTPResponse(ParamHTTPResponse{
		Code:      http.StatusBadRequest,
		Err:       errConstant.ErrBadRequest,
		CodeError: constants.CodeBadRequest,
		Gin:       c,
	})
}

func ValidationError(c *gin.Context, err error) {
	HTTPResponse(ParamHTTPResponse{
		Code:             http.StatusUnprocessableEntity,
		Message:          "入力内容に誤りがあります",
		Err:              err,
		CodeError:        constants.CodeValidationError,
		ValidationErrors: errWrap.ErrValidationResponse(err),
		Gin:              c,
	})
}

func Unauthorized(c *gin.Context, err error) {
	HTTPResponse(ParamHTTPResponse{
		Code:      http.StatusUnauthorized,
		Err:       err,
		CodeError: constants.CodeUnauthorized,
		Gin:       c,
	})
}
