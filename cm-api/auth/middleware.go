package auth

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID uint   `json:"userId"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&Claims{},
		func(t *jwt.Token) (interface{}, error) {
			return []byte(string(jwtSecret)), nil
		},
	)

	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func GenerateToken(claims *jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(string(jwtSecret)))
}

func JWTRefreshMiddleware(
	refreshBefore time.Duration, // e.g. 5 * time.Minute
) gin.HandlerFunc {
	return func(c *gin.Context) {

		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatus(401)
			return
		}

		claims, err := ParseToken(auth)
		if err != nil {
			c.AbortWithStatus(401)
			return
		}

		// Token expiration check
		exp := claims.RegisteredClaims.ExpiresAt.Time
		remaining := time.Until(exp)

		if remaining <= refreshBefore {
			// newClaims := *claims
			// newClaims.ExpiresAt = jwt.NewNumericDate(
			// 	time.Now().Add(time.Hour * 24),
			// )

			newToken, err := GenerateToken(&jwt.MapClaims{
				"userId": claims.UserID,
				"email":  claims.Email,
				"exp":    time.Now().Add(time.Hour * 24).Unix(),
			})
			if err == nil {
				// OPTION 1: Response header
				c.Header("X-Refreshed-Token", newToken)
			}
		}

		// Make claims available to handlers
		c.Set("userId", claims.UserID)

		c.Set("user", claims.Email)

		c.Next()
	}
}
