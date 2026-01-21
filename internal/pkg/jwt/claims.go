package jwt

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/golang-jwt/jwt"
)

type Claims jwt.MapClaims

const (
	// exp 过期时间
	Exp = "exp"
	// token发出时间
	Iat = "iat"
	// userId 用户ID
	UserID = "userId"
)

func (c Claims) Exp() (int64, error) {
	return c.Int64(Exp)
}

func (c Claims) Iat() (int64, error) {
	return c.Int64(Iat)
}

func (c Claims) Int64(key string) (int64, error) {
	v := c[key]
	switch v := v.(type) {
	case json.Number:
		return v.Int64()
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 0)
	default:
		return 0, fmt.Errorf("invalid value %v, type %T", v, v)
	}
}

// String try to convert to String by key
func (m Claims) String(key string) string {
	v := m[key]
	if v == nil {
		return ""
	}

	switch v := v.(type) {
	case json.Number:
		return v.String()
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)
	case string:
		return v
	default:
		return ""
	}
}

// Bool try to convert to bool by key
func (m Claims) Bool(key string) (bool, error) {
	v := m[key]
	if v == nil {
		return false, fmt.Errorf("invalid key '%v'", key)
	}

	switch v := v.(type) {
	case bool:
		return v, nil
	default:
		return false, fmt.Errorf("invalid value '%v' type '%T'", v, v)
	}
}
