// internal/middleware/auth_middleware.go
package middleware

import (
    "authService/internal/utils"
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
            c.Abort()
            return
        }

        claims, err := utils.VerifyToken(tokenString)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        userID, err := uuid.Parse(claims["user_id"].(string))
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID in token"})
            c.Abort()
            return
        }

        c.Set("userID", userID)
        c.Set("userEmail", claims["email"].(string))
        c.Set("userRole", claims["role"].(string))
        c.Next()
    }
}