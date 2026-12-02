package helpers

import (
	"errors"
	"os"
	"strconv"
	"time"

	"go-fiber-gorm/models/entity"

	"github.com/golang-jwt/jwt/v5"
)

// Custom JWT Claims
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Generate JWT Token
func GenerateJWT(user entity.User) (string, error) {

	// Ambil JWT Secret
	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		return "", errors.New("JWT_SECRET is not configured")
	}

	// Ambil masa berlaku token dari environment
	expiredHours := 24

	if value := os.Getenv("JWT_EXPIRED"); value != "" {
		hours, err := strconv.Atoi(value)

		if err != nil || hours <= 0 {
			return "", errors.New("invalid JWT_EXPIRED configuration")
		}

		expiredHours = hours
	}

	// Buat JWT Claims
	claims := JWTClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expiredHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// Buat token menggunakan HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token menggunakan JWT Secret
	signedToken, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		return "", err
	}

	return signedToken, nil
}
