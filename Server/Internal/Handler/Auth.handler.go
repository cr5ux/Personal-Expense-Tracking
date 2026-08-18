package Handler

import (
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

	loginResponse, err := h.service.RefreshToken(context)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.SetCookie("accessToken", loginResponse.AccessToken, 60*15, "/", "", false, true)
	context.SetCookie("refreshToken", loginResponse.RefreshToken, 60*60*24*7, "/", "", false, true)

	context.JSON(http.StatusOK, loginResponse)

}

func (h *authHandler) Logout(context *gin.Context) {

	err := h.service.Logout(context)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Logout successful"})

}
