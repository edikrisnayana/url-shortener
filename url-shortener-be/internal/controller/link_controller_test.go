package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"url-shortener-be/internal/entity"
	"url-shortener-be/internal/service"
)

type fakeLinkService struct {
	createCalls int
	createErr   error
	getErr      error
	link        *entity.Link
}

func (f *fakeLinkService) Create(_ context.Context, _ string) (*entity.Link, error) {
	f.createCalls++
	return f.link, f.createErr
}

func (f *fakeLinkService) Get(_ context.Context, _ string) (*entity.Link, error) {
	return f.link, f.getErr
}

func (f *fakeLinkService) List(_ context.Context, _, _ int) ([]entity.Link, error) {
	return []entity.Link{}, nil
}

func (f *fakeLinkService) Update(_ context.Context, _, _ string) (*entity.Link, error) {
	return f.link, nil
}

func (f *fakeLinkService) Delete(_ context.Context, _ string) error {
	return nil
}

func newTestHandler(service service.LinkService) http.Handler {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewLinkController(service).RegisterRoutes(router)
	return router
}

func TestCreateLinkReturnsCreatedJSON(t *testing.T) {
	service := &fakeLinkService{link: &entity.Link{ID: "id", OriginalURL: "https://example.com"}}
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"original_url":"https://example.com"}`))
	response := httptest.NewRecorder()
	newTestHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}
	if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", response.Header().Get("Content-Type"))
	}
	var got entity.Link
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "id" || service.createCalls != 1 {
		t.Fatalf("response = %+v, service calls = %d", got, service.createCalls)
	}
}

func TestCreateLinkRejectsMalformedJSON(t *testing.T) {
	service := &fakeLinkService{}
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"original_url":`))
	response := httptest.NewRecorder()
	newTestHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || service.createCalls != 0 {
		t.Fatalf("status = %d, service calls = %d; want 400 and no service call", response.Code, service.createCalls)
	}
}

func TestCreateLinkRejectsMultipleJSONValues(t *testing.T) {
	service := &fakeLinkService{}
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"original_url":"https://example.com"} null`))
	response := httptest.NewRecorder()
	newTestHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest || service.createCalls != 0 {
		t.Fatalf("status = %d, service calls = %d; want 400 and no service call", response.Code, service.createCalls)
	}
}

func TestGetMissingLinkReturnsNotFoundJSON(t *testing.T) {
	service := &fakeLinkService{getErr: entity.ErrNotFound}
	request := httptest.NewRequest(http.MethodGet, "/links/f47ac10b-58cc-4372-a567-0e02b2c3d479", nil)
	response := httptest.NewRecorder()
	newTestHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if body["status"] != float64(http.StatusNotFound) || body["message"] != "link not found" {
		t.Fatalf("error response = %v", body)
	}
}

func TestUnexpectedServiceErrorDoesNotLeakDetails(t *testing.T) {
	service := &fakeLinkService{createErr: errors.New("database password leaked")}
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(`{"original_url":"https://example.com"}`))
	response := httptest.NewRecorder()
	newTestHandler(service).ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "database password leaked") {
		t.Fatalf("response leaked internal error: %s", response.Body.String())
	}
}
