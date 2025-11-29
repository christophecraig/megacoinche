package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/christophecraig/megacoinche/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestJWTMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test case 1: Valid token
	t.Run("Valid token allows access", func(t *testing.T) {
		// Generate a valid token first
		token, err := utils.GenerateJWT(1, "testuser", "test@example.com")
		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		router := gin.Default()
		router.Use(JWTMiddleware())
		router.GET("/protected", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{ "message": "Access granted" })
		})

		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer " + token)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	// Test case 2: No Authorization header
	t.Run("Missing Authorization header returns 401", func(t *testing.T) {
		router := gin.Default()
		router.Use(JWTMiddleware())
		router.GET("/protected", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{ "message": "Access granted" })
		})

		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		// No Authorization header set

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// Test case 3: Invalid token format
	t.Run("Invalid token format returns 401", func(t *testing.T) {
		router := gin.Default()
		router.Use(JWTMiddleware())
		router.GET("/protected", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{ "message": "Access granted" })
		})

		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "InvalidFormatToken")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// Test case 4: Invalid token
	t.Run("Invalid token returns 401", func(t *testing.T) {
		router := gin.Default()
		router.Use(JWTMiddleware())
		router.GET("/protected", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{ "message": "Access granted" })
		})

		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer invalid.token.here")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// Test case 5: Malformed Bearer token
	t.Run("Malformed Bearer token returns 401", func(t *testing.T) {
		router := gin.Default()
		router.Use(JWTMiddleware())
		router.GET("/protected", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{ "message": "Access granted" })
		})

		req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "BearerInvalidFormat")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
