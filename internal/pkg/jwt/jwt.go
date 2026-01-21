package jwt

import (
	"time"

	"github.com/golang-jwt/jwt"
)

const (
	alg = "HS256" // signing algorithm
)

// Generate generate jwt token
func Generate(key string, timeoutSecond int64, claims Claims) (string, error) {
	now := time.Now()
	claims[Exp] = now.Add(time.Duration(timeoutSecond) * time.Second).Unix()
	claims[Iat] = now.Unix()
	token := jwt.NewWithClaims(jwt.GetSigningMethod(alg), jwt.MapClaims(claims))
	tokenString, err := token.SignedString(key)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
