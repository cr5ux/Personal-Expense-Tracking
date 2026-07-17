package test

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	"PersonalExpenseTracking/Internal/Handler"
	"PersonalExpenseTracking/Internal/Model"
	"PersonalExpenseTracking/Internal/Repo"
	"PersonalExpenseTracking/Internal/db"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func Test_CreateUser_Login_GetAllBudgets(t *testing.T) {

	gin.SetMode(gin.TestMode)
	db, err := db.Connect()
	if err != nil {
		t.Error("Failed to connect to database", err)
	}

	userRepo := Repo.NewUserRepository(db)
	handler := Handler.NewUserHandler(userRepo)

	budgetRepo := Repo.NewBudgetRepository(db)
	budgetHandler := Handler.NewBudgetHandler(budgetRepo)

	router := gin.New()
	aut := router.Group("/api")
	{
		aut.POST("/users/create", handler.CreateUser)
		aut.POST("/auth/login", handler.Login)
	}
	budget := router.Group("/api/budget")
	budget.Use(auth.Middleware())
	{
		budget.GET("/all", budgetHandler.GetAllBudgets)
	}

	// create user

	user := Model.User{
		UserID:   "Aiy13",
		FullName: "John Johnny",
		Email:    "iid@gmail.com",
		Username: "iii",
		Password: "password",
	}
	userJSON, _ := json.Marshal(user)

	req := httptest.NewRequest("POST", "/api/users/create", bytes.NewBuffer(userJSON))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	//login

	reqLogin := httptest.NewRequest("POST", "/api/auth/login?username="+user.Username+"&password="+user.Password, nil)

	recLogin := httptest.NewRecorder()

	router.ServeHTTP(recLogin, reqLogin)
	assert.Equal(t, http.StatusOK, recLogin.Code)

	cookies := recLogin.Result().Cookies()
	var accessToken string
	for _, cookie := range cookies {
		if cookie.Name == "accessToken" {
			accessToken = cookie.Value
			break
		}
	}

	//get all budget

	reqBudget := httptest.NewRequest("GET", "/api/budget/all", nil)
	reqBudget.AddCookie(&http.Cookie{
		Name:  "accessToken",
		Value: accessToken,
	})

	recBudget := httptest.NewRecorder()

	router.ServeHTTP(recBudget, reqBudget)
	assert.Equal(t, http.StatusOK, recBudget.Code)
}

