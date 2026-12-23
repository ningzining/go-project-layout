package token

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
)

type Config struct {
	Key     string `json:"key" yaml:"key"`
	Timeout int64  `json:"timeout" yaml:"timeout"`
}

type UserClaims struct {
	ID    uint
	Phone string
}

const userClaimsKey = "userClaimsKey"

// Sign generate jwt token
func Sign(key string, timeoutSecond int64, claims *UserClaims) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		userClaimsKey: claims,
		"nbf":         now.Unix(),
		"iat":         now.Unix(),
		"exp":         now.Add(time.Duration(timeoutSecond) * time.Second).Unix(),
	})
	return token.SignedString([]byte(key))
}

func Parse(tokenString string, key string) (*UserClaims, error) {
	jwtToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("signature is invalid")
		}
		return []byte(key), nil
	})
	if err != nil {
		return nil, errors.New("jwt token parse error")
	}
	mapClaims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("jwt token parse claims error")
	}
	if !jwtToken.Valid {
		return nil, errors.New("jwt token invalid")
	}
	raw, err := json.Marshal(mapClaims[userClaimsKey])
	if err != nil {
		return nil, errors.New("jwt token parse claims error")
	}
	var claims UserClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return nil, errors.New("jwt token parse claims error")
	}
	return &claims, nil
}
