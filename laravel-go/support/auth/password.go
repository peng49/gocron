package auth

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"fmt"
	"math/big"

	"app/models"
)

const saltChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// HashPassword reproduces gocron's legacy md5(password + salt) format.
func HashPassword(password, salt string) string {
	sum := md5.Sum([]byte(password + salt))
	return fmt.Sprintf("%x", sum)
}

func MatchPassword(password, salt, hash string) bool {
	return HashPassword(password, salt) == hash
}

func NewSalt() string {
	b := make([]byte, 6)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(saltChars))))
		if err != nil {
			b[i] = saltChars[0]
			continue
		}
		b[i] = saltChars[n.Int64()]
	}
	return string(b)
}

// SetPassword updates one user's legacy password hash.
func SetPassword(ctx context.Context, uid int, password string) error {
	salt := NewSalt()
	return models.SetUserPassword(ctx, uid, HashPassword(password, salt), salt)
}
