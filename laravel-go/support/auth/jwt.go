package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"app/models"
)

const tokenDuration = 4 * time.Hour

type Claims struct {
	UID      int
	Username string
	IsAdmin  int8
}

func Sign(user models.User, secret string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"exp":      now.Add(tokenDuration).Unix(),
		"iat":      now.Unix(),
		"issuer":   "gocron",
		"uid":      user.ID,
		"username": user.Name,
		"is_admin": user.IsAdmin,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func Parse(tokenString, secret string) (*Claims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	uid, _ := claims["uid"].(float64)
	admin, _ := claims["is_admin"].(float64)
	username, _ := claims["username"].(string)
	return &Claims{UID: int(uid), Username: username, IsAdmin: int8(admin)}, nil
}

type contextKey struct{}

var claimsKey contextKey

func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

func From(ctx context.Context) *Claims {
	c, _ := ctx.Value(claimsKey).(*Claims)
	return c
}
