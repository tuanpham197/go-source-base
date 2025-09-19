package auth

import (
	"time"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

type PayloadClaims struct {
	jwt.StandardClaims
}

func GenerateTokenJWT(payload jwt.Claims) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, payload)
	return token.SignedString([]byte(global.Config.JWT.JWT_SECRET))

}

func CreateToken(uuidToken string) (string, error) {
	// Create a new JWT token
	timeEx := global.Config.JWT.JWT_EXPIRATION
	if timeEx == "" {
		timeEx = "1h"
	}

	expiration, err := time.ParseDuration(timeEx)
	if err != nil {
		return "", err
	}

	return GenerateTokenJWT(&PayloadClaims{
		StandardClaims: jwt.StandardClaims{
			Id:        uuid.New().String(),
			ExpiresAt: time.Now().Add(expiration).Unix(),
			IssuedAt:  time.Now().Unix(),
			Issuer:    "blog_api",
			Subject:   uuidToken,
		},
	})
}
