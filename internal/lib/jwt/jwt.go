package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTToken struct {
	AccessToken string
	RefreshToken string
}

type AccessClaims struct {
	UserID uint `json:"user_id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

func NewJWTToken(accessToken, refreshToken string) *JWTToken {

	return &JWTToken{AccessToken: accessToken, RefreshToken: refreshToken}

}

func GenerationAccessToken(id uint, role string) (string, error) {

	var accessToken = []byte(os.Getenv("ACCESS_SECRET"))

	claims := AccessClaims{
		UserID: id,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "ticket-booking-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, err := token.SignedString(accessToken)
    if err != nil {
    	return "", err
    }

 	return tokenString, nil

}

func GenerationRefreshToken(id uint) (string, error) {

	var refreshToken = []byte(os.Getenv("REFRESH_SECRET"))

	claims := RefreshClaims{
		UserID: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "ticket-booking-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, err := token.SignedString(refreshToken)
    if err != nil {
    	return "", err
    }

 	return tokenString, nil

}