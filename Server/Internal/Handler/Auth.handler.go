package Handler

import (
	auth "PersonalExpenseTracking/Internal/Auth"
	"PersonalExpenseTracking/Internal/Services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type authHandler struct {
	service Services.AuthService
}

func NewAuthHandler(service Services.AuthService) *authHandler {
	return &authHandler{service: service}
}

func (h *authHandler) Login(c *gin.Context) {

	url := h.service.Login()
	log.Default().Println("handler", url)
	c.Redirect(http.StatusTemporaryRedirect, url)

}

func (h *authHandler) Callback(c *gin.Context) {

	loginResponse, err := h.service.Authenticate(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.SetCookie("accessToken", loginResponse.AccessToken, 60*15, "/", "", false, true)
	c.SetCookie("refreshToken", loginResponse.RefreshToken, 60*60*24*7, "/", "", false, true)

	c.JSON(http.StatusOK, loginResponse)

}

func (h *authHandler) RefreshToken(context *gin.Context) {

	token := context.Query("refreshToken")

	claims, err := auth.ValidateRefreshToken(token)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	AccessToken, err := auth.CreateAccessToken(&auth.JWTClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	})
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"accessToken": AccessToken})

}
