package middleware

import (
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

		if authHeader == "" {
			c.AbortWithStatus(401)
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
			c.AbortWithStatus(401)
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}
