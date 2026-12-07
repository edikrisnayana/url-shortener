package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"url-shortener-be/internal/entity"
)

type errorResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func writeJSON(ctx *gin.Context, status int, value any) {
	ctx.JSON(status, value)
}

func writeError(ctx *gin.Context, status int, message string) {
	writeJSON(ctx, status, errorResponse{Message: message, Status: status})
}

func writeServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, entity.ErrNotFound):
		writeError(ctx, http.StatusNotFound, "link not found")
	case errors.Is(err, entity.ErrValidation):
		writeError(ctx, http.StatusBadRequest, err.Error())
	default:
		writeError(ctx, http.StatusInternalServerError, "internal server error")
	}
}
