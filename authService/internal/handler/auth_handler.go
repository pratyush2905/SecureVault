package handler

import (
    "authService/internal/database"
    "authService/internal/models"
    "authService/internal/utils"
    "net/http"
    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"
	"strings"
	"os"
	"log"
)

type AuthHandler struct {
    repo *database.AuthRepository
}

func NewAuthHandler(repo *database.AuthRepository) *AuthHandler {
    return &AuthHandler{repo: repo}
}

func (h *AuthHandler) Register(c *gin.Context) {
    var req models.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check if user already exists
    existingUser, _ := h.repo.GetUserByEmail(req.Email)
    if existingUser != nil {
        c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
        return
    }

    user := &models.User{
        Email: req.Email,
        Name:  req.Name,
        Role:  "user",
    }

    if err := h.repo.CreateUser(user, req.Password); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }

    token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    user.PasswordHash = ""
    c.JSON(http.StatusCreated, models.AuthResponse{
        Token: token,
        User:  *user,
    })

	go func() {
    // Call user service to create profile (async)
    userServiceURL := os.Getenv("USER_SERVICE_URL")
    if userServiceURL == "" {
        userServiceURL = "http://localhost:8082"
    }
    
    client := &http.Client{}
    req, err := http.NewRequest("POST", userServiceURL+"/api/users/internal/profile", nil)
    if err != nil {
        log.Printf("Failed to create request for user profile: %v", err)
        return
    }
    
    req.Header.Set("X-User-ID", user.ID.String())
    req.Header.Set("X-Internal-Request", "true")
    
    resp, err := client.Do(req)
    if err != nil {
        log.Printf("Failed to create user profile: %v", err)
        return
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated {
        log.Printf("Failed to create user profile, status: %d", resp.StatusCode)
    }
}()
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req models.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user, err := h.repo.GetUserByEmail(req.Email)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    token, err := utils.GenerateToken(user.ID, user.Email, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    user.PasswordHash = "" // Don't return password hash
    c.JSON(http.StatusOK, models.AuthResponse{
        Token: token,
        User:  *user,
    })
}

func (h *AuthHandler) Profile(c *gin.Context) {
    userID, exists := c.Get("userID")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    user, err := h.repo.GetUserByID(userID.(uuid.UUID))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    user.PasswordHash = ""
    c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) ValidateToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
		return
	}

	claims, err := utils.VerifyToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	userID, err := uuid.Parse(claims["user_id"].(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID in token"})
		return
	}

	user, err := h.repo.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	// Don't return password hash
	user.PasswordHash = ""
	c.JSON(http.StatusOK, user)
}