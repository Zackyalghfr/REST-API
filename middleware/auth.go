package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthRequired(context *gin.Context) {
	// ambil header bearer token
	parts := strings.Fields(context.GetHeader("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak ditemukan"})
		return
	}
	tokenString := strings.Trim(parts[1], "\"") 

	// verif token header, payload, signature
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau kedaluwarsa"})
		return
	}

	// 3. ambil user id dari klaim "sub"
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

	// titip key dan value lalu lanjut ke handler
	context.Set("userId", uint(sub))
	context.Next()
}