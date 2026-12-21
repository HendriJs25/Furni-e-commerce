package auth

import (
	"errors"
	"furni/internal/common/response"
	errConstant "furni/internal/constants/error"
	"furni/internal/domain/dto/request"
	"furni/internal/logger"
	authservice "furni/internal/services/auth"
	"net/http"

	"github.com/gin-gonic/gin"
	customValidator "github.com/go-playground/validator/v10"
)

type Handler struct {
	authService authservice.Service
	validate    *customValidator.Validate
}

func NewHandler(authService authservice.Service, validate *customValidator.Validate) *Handler {
	return &Handler{
		authService: authService,
		validate:    validate,
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req request.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.ValidationError(c, err)
		return
	}

	result, err := h.authService.Login(c.Request.Context(), request.ToLoginInput(req))
	if err != nil {
		switch {
		case errors.Is(err, errConstant.ErrInvalidCredentials):
			response.Unauthorized(c, err)
			return
		default:
			logger.WithContext(c.Request.Context()).WithError(err).Error("failed to log in")
			response.InternalServerError(c)
			return
		}
	}

	response.HTTPResponse(response.ParamHTTPResponse{
		Code:      http.StatusOK,
		Message:   "ログインに成功しました",
		CSRFToken: &result.CSRFToken,
		Gin:       c,
	})
}
