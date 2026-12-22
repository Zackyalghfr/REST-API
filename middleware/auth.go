package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthRequired(context *gin.Context) {
	// 1. ambil header "Authorization: Bearer token"
	authHeader := context.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak ditemukan"})
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// 2. verifikasi token (tanda tangan, algoritma, masa berlaku)
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau kedaluwarsa"})
		return
	}

	// 3. ambil user id dari klaim 
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}
	sub, ok := claims["sub"].(float64)
	if !ok {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	// 4. titipkan ke context, lanjut ke handler
	context.Set("userId", uint(sub))
	context.Next()
}