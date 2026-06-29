package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Middleware() gin.HandlerFunc {
	return func(context *gin.Context) {

		accessToken, err := context.Cookie("accessToken")
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		claims, err := ValidateAccessToken(accessToken)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		context.Set("userID", claims.UserID)
		context.Next()
	}
}
