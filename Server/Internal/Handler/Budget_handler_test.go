package Handler

import (
	// "PersonalExpenseTracking/Internal/Model"

	model "PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func budgetRouter(handler *BudgetHandler, userID string) *gin.Engine {

	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Replicate the auth middleware's only side-effect: setting "userID".
	fakeAuth := func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	}

	api := r.Group("/api")
	budget := api.Group("/budget")
	budget.Use(fakeAuth)
	{
		budget.GET("/id/:id", handler.GetBudgetByID)
		budget.GET("/amount", handler.GetBudgetByAmount)
		budget.GET("/date", handler.GetBudgetByDate)
		budget.GET("/all", handler.GetAllBudgets)

		budget.PUT("/update", handler.UpdateBudget)
		budget.POST("/create", handler.CreateBudget)
	}
	return r
}

func budgetRouterNoAuth(handler *BudgetHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	budget := api.Group("/budget")
	{
		budget.GET("/id/:id", handler.GetBudgetByID)
		budget.GET("/amount", handler.GetBudgetByAmount)
		budget.GET("/date", handler.GetBudgetByDate)
		budget.GET("/all", handler.GetAllBudgets)

		budget.PUT("/update", handler.UpdateBudget)
		budget.POST("/create", handler.CreateBudget)
	}
	return r
}

func TestCreateBudget(t *testing.T) {

}

func TestUpdateBudget(t *testing.T) {

}

func TestGetBudgetByID(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		withAuth       bool
		mockReturn     *model.Budget
		mockErr        error
		expectedStatus int
	}{
		{
			name:     "success",
			id:       "BGT23",
			withAuth: true,
			mockReturn: &model.Budget{

				BudgetID: "BGT23",
				UserID:   "21ERT",
				SetDate:  "2026-06-01T00:00:00Z",
				Amount:   5000,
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
			mockReturn:     &model.Budget{},
			mockErr:        errors.New("sql: sql: no rows in result set"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unauthorized – no userID in context",
			id:             "BGT23",
			withAuth:       false,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(Repo.MockBudgetRepository)

			h := NewBudgetHandler(mockRepo)

			if tt.withAuth && tt.id != "" {
				mockRepo.On("GetBudgetByID", "GetBudgetByID", mock.Anything, tt.id).Return(tt.mockReturn, tt.mockErr)

			}

			var r *gin.Engine
			if tt.withAuth {
				r = budgetRouter(h, "")
			} else {
				r = budgetRouterNoAuth(h)
			}

			req, _ := http.NewRequest(http.MethodGet, "/api/budget/id/"+tt.id, nil)

			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var got model.Budget

				log.Default().Println("here")
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
				assert.Equal(t, tt.mockReturn.Amount, got.Amount)
				assert.Equal(t, tt.mockReturn.BudgetID, got.BudgetID)
				assert.Equal(t, tt.mockReturn.SetDate, got.SetDate)
				assert.Equal(t, tt.mockReturn.UserID, got.UserID)
			}

			mockRepo.AssertExpectations(t)

		})
	}

}

func TestGetAllBudgets(t *testing.T) {

}

func TestGetBudgetByAmount(t *testing.T) {

}

func TestGetBudgetByDate(t *testing.T) {

}
