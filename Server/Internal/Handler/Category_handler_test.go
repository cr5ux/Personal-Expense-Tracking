package Handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	model "PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// buildRouter creates a test-mode gin engine that mirrors the real category
// routes (prefix /api/category) and injects a fake JWT userID so the handler's
// auth check passes.  The real auth.Middleware() is intentionally bypassed
// because it calls ValidateAccessToken which needs a signed JWT secret.
func buildRouter(h *CategoryHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Replicate the auth middleware's only side-effect: setting "userID".
	fakeAuth := func(c *gin.Context) {
		c.Set("userID", "test-user-id")
		c.Next()
	}

	api := r.Group("/api")
	cat := api.Group("/category")
	cat.Use(fakeAuth)
	{
		cat.GET("/ByID/:id", h.GetByID)
		cat.GET("/ByName/:name", h.GetByName)
		cat.GET("/", h.GetAll)
	}
	return r
}

// buildRouterNoAuth creates a router WITHOUT the auth middleware, used to test
// the "unauthorized" path (handler checks context.Get("userID")).
func buildRouterNoAuth(h *CategoryHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	cat := api.Group("/category")
	{
		cat.GET("/ByID/:id", h.GetByID)
		cat.GET("/ByName/:name", h.GetByName)
		cat.GET("/", h.GetAll)
	}
	return r
}

// ─────────────────────────────────────────────────────────────────────────────
// TestGetByID
// ─────────────────────────────────────────────────────────────────────────────

func TestGetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		withAuth       bool
		mockReturn     *model.Category
		mockErr        error
		expectedStatus int
	}{
		{
			name:     "success",
			id:       "CAT01",
			withAuth: true,
			mockReturn: &model.Category{
				CategoryID:          "CAT01",
				CategoryName:        "Housing",
				CategoryDescription: "Shelter and home operations.",
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "No param",
			id:             "",
			withAuth:       true,
			mockReturn:     nil,
			mockErr:        errors.New("404 page not found"),
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "repo error returns 500",
			id:             "bad-id",
			withAuth:       true,
			mockReturn:     &model.Category{},
			mockErr:        errors.New("sql: sql: no rows in result set"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unauthorized – no userID in context",
			id:             "CAT01",
			withAuth:       false,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(Repo.MockCategoryRepository)

			h := NewCategoryHandler(mockRepo)

			if tt.withAuth && tt.id != "" {
				mockRepo.On("GetByID", "GetByID", mock.Anything, tt.id).Return(tt.mockReturn, tt.mockErr)

			}

			var r *gin.Engine
			if tt.withAuth {
				r = buildRouter(h)
			} else {
				r = buildRouterNoAuth(h)
			}

			req, _ := http.NewRequest(http.MethodGet, "/api/category/ByID/"+tt.id, nil)

			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var got model.Category

				log.Default().Println("here")
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
				assert.Equal(t, tt.mockReturn.CategoryName, got.CategoryName)
				assert.Equal(t, tt.mockReturn.CategoryID, got.CategoryID)
			}

			mockRepo.AssertExpectations(t)

		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestGetByName
// ─────────────────────────────────────────────────────────────────────────────

func TestGetByName(t *testing.T) {
	tests := []struct {
		name           string
		categoryName   string
		withAuth       bool
		mockReturn     *model.Category
		mockErr        error
		expectedStatus int
	}{
		{
			name:         "success",
			categoryName: "Housing",
			withAuth:     true,
			mockReturn: &model.Category{
				CategoryID:          "CAT01",
				CategoryName:        "Housing",
				CategoryDescription: "Shelter and home operations.",
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "No param",
			categoryName:   "",
			withAuth:       true,
			mockReturn:     nil,
			mockErr:        errors.New("404 page not found"),
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "500 - no data with this name",
			categoryName:   "bad-id",
			withAuth:       true,
			mockReturn:     &model.Category{},
			mockErr:        errors.New("sql: sql: no rows in result set"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unauthorized – no userID in context",
			categoryName:   "Name",
			withAuth:       false,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mockRepo := new(Repo.MockCategoryRepository)

			if tt.withAuth && tt.categoryName != "" {
				// MockCategoryRepository.GetByName calls m.Called("GetByName", ctx, name)
				mockRepo.On("GetByName", "GetByName", mock.Anything, tt.categoryName).
					Return(tt.mockReturn, tt.mockErr)
			}

			h := NewCategoryHandler(mockRepo)
			var r *gin.Engine
			if tt.withAuth {
				r = buildRouter(h)
			} else {
				r = buildRouterNoAuth(h)
			}

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/category/ByName/"+tt.categoryName, nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var got model.Category
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
				assert.Equal(t, tt.mockReturn.CategoryName, got.CategoryName)
				assert.Equal(t, tt.mockReturn.CategoryID, got.CategoryID)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestGetAll
// ─────────────────────────────────────────────────────────────────────────────

func TestGetAll(t *testing.T) {
	tests := []struct {
		name           string
		withAuth       bool
		mockReturn     []*model.Category
		mockErr        error
		expectedStatus int
		expectedLen    int
	}{
		{
			name:     "success – returns all categories",
			withAuth: true,
			mockErr:  nil,
			mockReturn: []*model.Category{
				{
					CategoryID:          "CAT01",
					CategoryName:        "Housing",
					CategoryDescription: "Shelter and home operations.",
				},
				{
					CategoryID:          "CAT02",
					CategoryName:        "Food",
					CategoryDescription: "Groceries and dining out.",
				},
				{
					CategoryID:          "CAT03",
					CategoryName:        "Transportation",
					CategoryDescription: "Commuting and travel costs.",
				},
				{
					CategoryID:          "CAT04",
					CategoryName:        "Utilities",
					CategoryDescription: "Bills like electricity, water, and internet.",
				},
				{
					CategoryID:          "CAT05",
					CategoryName:        "Entertainment",
					CategoryDescription: "Leisure activities and subscriptions.",
				},
				{
					CategoryID:          "CAT06",
					CategoryName:        "Personal Care",
					CategoryDescription: "Health, hygiene, and wellness.",
				},
			},
			expectedStatus: http.StatusOK,
			expectedLen:    6,
		},
		{
			name:           "unauthorized – no userID in context",
			withAuth:       false,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(Repo.MockCategoryRepository)

			if tt.withAuth {
				// MockCategoryRepository.GetAll calls m.Called("GetAll", ctx)
				mockRepo.On("GetAll", "GetAll", mock.Anything).
					Return(tt.mockReturn, tt.mockErr)
			}

			h := NewCategoryHandler(mockRepo)
			var r *gin.Engine
			if tt.withAuth {
				r = buildRouter(h)
			} else {
				r = buildRouterNoAuth(h)
			}

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/category/", nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var got []*model.Category
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
				assert.Len(t, got, tt.expectedLen)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
