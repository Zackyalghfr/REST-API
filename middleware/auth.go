package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthRequired(context *gin.Context) {
	// mengambil barier token
	authHeader := context.GetHeader("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer") {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak ditemukan"})
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer")

	// verifikasi token header, payload, signature
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau kedaluwarsa"})
		return
	}

	// ambil userid dari claim token jwt 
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

	// tempat menampung userid dan value nya untuk nanti diambil oleh handler
	context.Set("userId", uint(sub))
	context.Next()
}