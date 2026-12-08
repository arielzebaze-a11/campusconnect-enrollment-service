package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthContext(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Priorité aux en-têtes injectés par l'API Gateway (X-User-Id / X-User-Role)
		if userID := c.GetHeader("X-User-Id"); userID != "" {
			c.Set("user_id", userID)
			c.Set("role", c.GetHeader("X-User-Role"))
			c.Next()
			return
		}

		// 2. Fallback : vérification directe du Bearer JWT (appels directs hors Gateway)
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentification requise"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token JWT invalide ou expiré"})
			return
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if sub, exists := claims["sub"]; exists {
				c.Set("user_id", sub)
			} else if uid, exists := claims["userId"]; exists {
				c.Set("user_id", uid)
			}
			c.Set("role", claims["role"])
		}
		c.Next()
	}
}