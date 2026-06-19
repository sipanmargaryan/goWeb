package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"goWeb/internal/auth"
)

func Auth(
	authService auth.AuthService,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader(
			"Authorization",
		)

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(
			authHeader,
			"Bearer ",
		)

		claims, err := authService.ValidateAccessToken(
			token,
		)

		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}
