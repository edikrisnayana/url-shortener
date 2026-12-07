package controller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"url-shortener-be/internal/service"
)

type LinkController struct {
	service service.LinkService
}

func NewLinkController(service service.LinkService) *LinkController {
	return &LinkController{service: service}
}

func (c *LinkController) RegisterRoutes(router gin.IRoutes) {
	router.POST("/links", c.create)
	router.GET("/links", c.list)
	router.GET("/links/:id", c.get)
	router.PUT("/links/:id", c.update)
	router.DELETE("/links/:id", c.delete)
}

type linkRequest struct {
	OriginalURL string `json:"original_url"`
}

func (c *LinkController) create(ctx *gin.Context) {
	var request linkRequest
	if err := decodeJSON(ctx, &request); err != nil {
		writeError(ctx, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	link, err := c.service.Create(ctx.Request.Context(), request.OriginalURL)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}
	writeJSON(ctx, http.StatusCreated, link)
}

func (c *LinkController) get(ctx *gin.Context) {
	link, err := c.service.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		writeServiceError(ctx, err)
		return
	}
	writeJSON(ctx, http.StatusOK, link)
}

func (c *LinkController) list(ctx *gin.Context) {
	limit, err := queryInt(ctx, "limit", 20)
	if err != nil {
		writeError(ctx, http.StatusBadRequest, "limit must be an integer")
		return
	}
	offset, err := queryInt(ctx, "offset", 0)
	if err != nil {
		writeError(ctx, http.StatusBadRequest, "offset must be an integer")
		return
	}

	links, err := c.service.List(ctx.Request.Context(), limit, offset)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}
	writeJSON(ctx, http.StatusOK, links)
}

func (c *LinkController) update(ctx *gin.Context) {
	var request linkRequest
	if err := decodeJSON(ctx, &request); err != nil {
		writeError(ctx, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	link, err := c.service.Update(ctx.Request.Context(), ctx.Param("id"), request.OriginalURL)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}
	writeJSON(ctx, http.StatusOK, link)
}

func (c *LinkController) delete(ctx *gin.Context) {
	if err := c.service.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		writeServiceError(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func decodeJSON(ctx *gin.Context, destination any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(ctx.Writer, ctx.Request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("request body contains multiple JSON values")
		}
		return err
	}
	return nil
}

func queryInt(ctx *gin.Context, key string, defaultValue int) (int, error) {
	value := ctx.Query(key)
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}
