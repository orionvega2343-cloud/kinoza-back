package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kinoza-back/internal/friends/domain"
	"kinoza-back/internal/friends/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const (
	testUserID  = "550e8400-e29b-41d4-a716-446655440000"
	testBlockID = "550e8400-e29b-41d4-a716-446655440001"
)

func setupBlockRouter(svc domain.BlockService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(func(c *gin.Context) {
		c.Set("user_id", testUserID)
	})
	h := NewBlockHandler(svc)
	r.POST("/blocks", h.Create)
	r.DELETE("/blocks", h.Unblock)
	r.GET("/blocks", h.List)
	return r
}

func TestBlockHandler_Create(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
	}{
		{name: "success", body: `{"blocked_user_id":"` + testBlockID + `"}`, wantStatus: http.StatusCreated},
		{name: "bad json", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "missing field", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "bad uuid", body: `{"blocked_user_id":"u2"}`, wantStatus: http.StatusBadRequest},
		{name: "block self", body: `{"blocked_user_id":"` + testUserID + `"}`, svcErr: domain.ErrBlockSelf, wantStatus: http.StatusBadRequest},
		{name: "already exists", body: `{"blocked_user_id":"` + testBlockID + `"}`, svcErr: domain.ErrBlockAlreadyExists, wantStatus: http.StatusConflict},
		{name: "db error", body: `{"blocked_user_id":"` + testBlockID + `"}`, svcErr: domain.ErrDB, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.BlockServiceMock)
			if tt.wantStatus == http.StatusCreated || tt.svcErr != nil {
				svc.On("Block", mock.Anything, testUserID, mock.Anything).Return(tt.svcErr)
			}
			r := setupBlockRouter(svc)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/blocks", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.NotContains(t, w.Body.String(), domain.ErrDB.Error())
			svc.AssertExpectations(t)
		})
	}
}

func TestBlockHandler_Unblock(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
	}{
		{name: "success", body: `{"blocked_user_id":"` + testBlockID + `"}`, wantStatus: http.StatusOK},
		{name: "bad json", body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "not found", body: `{"blocked_user_id":"` + testBlockID + `"}`, svcErr: domain.ErrBlockNotFound, wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.BlockServiceMock)
			if tt.wantStatus == http.StatusOK || tt.svcErr != nil {
				svc.On("Unblock", mock.Anything, testUserID, mock.Anything).Return(tt.svcErr)
			}
			r := setupBlockRouter(svc)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/blocks", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			svc.AssertExpectations(t)
		})
	}
}

func TestBlockHandler_List(t *testing.T) {
	tests := []struct {
		name       string
		svcErr     error
		wantStatus int
	}{
		{name: "success", wantStatus: http.StatusOK},
		{name: "db error", svcErr: domain.ErrDB, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.BlockServiceMock)
			svc.On("List", mock.Anything, testUserID).Return([]domain.Block{}, tt.svcErr)
			r := setupBlockRouter(svc)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/blocks", nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			svc.AssertExpectations(t)
		})
	}
}

func TestBlockHandler_NoUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	svc := new(mocks.BlockServiceMock)
	h := NewBlockHandler(svc)
	r.POST("/blocks", h.Create)
	r.DELETE("/blocks", h.Unblock)
	r.GET("/blocks", h.List)

	tests := []struct {
		name   string
		method string
		body   string
	}{
		{name: "create", method: http.MethodPost, body: `{"blocked_user_id":"` + testBlockID + `"}`},
		{name: "unblock", method: http.MethodDelete, body: `{"blocked_user_id":"` + testBlockID + `"}`},
		{name: "list", method: http.MethodGet},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, "/blocks", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}

	svc.AssertExpectations(t)
}
