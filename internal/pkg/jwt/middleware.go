package jwt

import (
	"alice/pkg/log"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

const JwtPayloadKey = "jwtPayload"

type Options struct {
	Realm   string `json:"realm"`
	Key     string `json:"key"`
	Timeout int64  `json:"timeout"`
}

type Middleware struct {
	Options Options
}

func NewMiddleware(options Options) *Middleware {
	return &Middleware{Options: options}
}

func (m *Middleware) Authn(c *gin.Context) {
	claims, err := m.getClaimsFromJWT(c)
	if err != nil {
		log.Errorf("get claims from jwt failed, err: %v", err)
		m.unauthorized(c, "get claims from jwt failed")
		return
	}

	// check exp
	exp, err := claims.Exp()
	if err != nil {
		log.Errorf("get exp from jwt failed, err: %v", err)
		m.unauthorized(c, err.Error())
		return
	}
	if exp <= time.Now().Unix() {
		log.Errorf("token is expired, exp: %d", exp)
		m.unauthorized(c, "token is expired")
		return
	}

	// check iat
	iat, err := claims.Iat()
	if err != nil {
		log.Errorf("get iat from jwt failed, err: %v", err)
		m.unauthorized(c, err.Error())
		return
	}
	if iat > time.Now().Unix() {
		log.Errorf("token iat is invalid, iat: %d", iat)
		m.unauthorized(c, "token iat is invalid")
		return
	}

	// set jwt payload to context
	c.Set(JwtPayloadKey, claims)

	c.Next()
}

func (m *Middleware) unauthorized(c *gin.Context, msg string) {
	c.Header("WWW-Authenticate", "JWT realm="+m.Options.Realm)
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusUnauthorized,
		"msg":  msg,
	})
	c.Abort()
}

func (m *Middleware) getClaimsFromJWT(c *gin.Context) (Claims, error) {
	token, err := m.parseToken(c, m.Options.Key)
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	return Claims(claims), nil
}

// ParseToken parse jwt token from gin context
func (m *Middleware) parseToken(c *gin.Context, key string) (*jwt.Token, error) {
	var token string
	var err error

	methods := []string{"header: Authorization", "query: token", "cookie: jwt"}
	for _, method := range methods {
		if len(token) > 0 {
			break
		}
		parts := strings.Split(strings.TrimSpace(method), ":")
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		switch k {
		case "header":
			token, err = m.jwtFromHeader(c, v)
		case "query":
			token, err = m.jwtFromQuery(c, v)
		case "cookie":
			token, err = m.jwtFromCookie(c, v)
		}
	}
	if err != nil {
		return nil, err
	}

	return jwt.Parse(token, func(j *jwt.Token) (interface{}, error) {
		// validate signing algorithm
		if jwt.GetSigningMethod(alg) != j.Method {
			return nil, InvalidSigningAlgorithmErr
		}
		return key, nil
	})
}

var (
	EmptyAuthHeaderErr         = errors.New("auth header is empty")
	EmptyQueryTokenErr         = errors.New("query token is empty")
	EmptyCookieTokenErr        = errors.New("cookie token is empty")
	InvalidSigningAlgorithmErr = errors.New("invalid signing algorithm")
)

func (m *Middleware) jwtFromHeader(c *gin.Context, key string) (string, error) {
	authHeader := c.Request.Header.Get(key)
	if authHeader == "" {
		return "", EmptyAuthHeaderErr
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && parts[0] == "Bearer") {
		return "", EmptyAuthHeaderErr
	}

	return parts[1], nil
}

func (m *Middleware) jwtFromQuery(c *gin.Context, key string) (string, error) {
	token := c.Query(key)

	if token == "" {
		return "", EmptyQueryTokenErr
	}

	return token, nil
}

func (m *Middleware) jwtFromCookie(c *gin.Context, key string) (string, error) {
	cookie, _ := c.Cookie(key)

	if cookie == "" {
		return "", EmptyCookieTokenErr
	}

	return cookie, nil
}
