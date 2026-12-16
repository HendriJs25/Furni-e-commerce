package response

import (
	errWrap "furni/internal/common/error"

	"github.com/gin-gonic/gin"
)

type BaseResponse struct {
	StatusCode       int                          `json:"status_code"`
	Message          any                          `json:"message"`
	IsError          bool                         `json:"is_error"`
	Code             *string                      `json:"code,omitempty"`
	ValidationErrors []errWrap.ValidationResponse `json:"validation_errors"`
}
type Response struct {
	Base       BaseResponse `json:"base"`
	Pagination any          `json:"pagination,omitempty"`
	Data       any          `json:"data,omitempty"`
	CSRFToken  *string      `json:"csrf_token,omitempty"`
}

type ParamHTTPResponse struct {
	Code             int
	Err              error
	Message          any
	Gin              *gin.Context
	Data             any
	Pagination       any
	CSRFToken        *string
	ValidationErrors []errWrap.ValidationResponse
	CodeError        *string
}

func HTTPResponse(param ParamHTTPResponse) {
	if param.Err == nil {
		param.Gin.JSON(param.Code, Response{
			Base: BaseResponse{
				StatusCode:       param.Code,
				Message:          param.Message,
				IsError:          false,
				ValidationErrors: []errWrap.ValidationResponse{},
			},
			Pagination: param.Pagination,
			Data:       param.Data,
			CSRFToken:  param.CSRFToken,
		})
		return
	}

	var message any
	if param.Message != nil {
		message = param.Message
	} else {
		message = errWrap.MessageJa(param.Err)
	}

	if param.ValidationErrors == nil {
		param.ValidationErrors = []errWrap.ValidationResponse{}
	}

	param.Gin.JSON(param.Code, Response{
		Base: BaseResponse{
			StatusCode:       param.Code,
			Message:          message,
			IsError:          true,
			Code:             param.CodeError,
			ValidationErrors: param.ValidationErrors,
		},
	})
	return
}
