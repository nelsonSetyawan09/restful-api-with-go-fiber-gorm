package helpers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"time"

	"go-fiber-gorm/models/entity"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID    uint   `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	TokenType string `json:"token_type"`

	jwt.RegisteredClaims
}

// Generate Access Token
func GenerateAccessToken(user entity.User) (string, error) {
	return generateToken(user, "access", GetAccessTokenDuration())
}

// Generate Refresh Token
func GenerateRefreshToken(user entity.User) (string, error) {
	return generateToken(user, "refresh", GetRefreshTokenDuration())
}

// Generate Token
func generateToken(
	user entity.User,
	tokenType string,
	duration time.Duration,
) (string, error) {

	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		return "", errors.New("JWT_SECRET is not configured")
	}

	// Generate random JTI
	randomBytes := make([]byte, 16)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	now := time.Now()

	claims := JWTClaims{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.Role,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ID:        hex.EncodeToString(randomBytes),
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString([]byte(jwtSecret))
}

// Parse JWT
func ParseJWT(tokenString string) (*JWTClaims, error) {

	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is not configured")
	}

	claims := new(JWTClaims)

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {

			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}

			return []byte(jwtSecret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}

	return claims, nil
}

// Access Token Duration
func GetAccessTokenDuration() time.Duration {

	minutes := 15

	if value := os.Getenv("ACCESS_TOKEN_EXPIRED"); value != "" {
		duration, err := strconv.Atoi(value)

		if err != nil || duration <= 0 {
			return 15 * time.Minute
		}

		minutes = duration
	}

	return time.Duration(minutes) * time.Minute
}

// Refresh Token Duration
func GetRefreshTokenDuration() time.Duration {

	days := 7

	if value := os.Getenv("REFRESH_TOKEN_EXPIRED"); value != "" {
		duration, err := strconv.Atoi(value)

		if err != nil || duration <= 0 {
			return 7 * 24 * time.Hour
		}

		days = duration
	}

	return time.Duration(days) * 24 * time.Hour
}

func GetTokenType() string {

	return "Bearer"
}

// Compatibility with old implementation
func GenerateJWT(user entity.User) (string, error) {
	return GenerateAccessToken(user)
}
