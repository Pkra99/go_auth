package jwt

import (
	"fmt"
	"log"
	"time"

	"github.com/Pkra99/go_auth/internal/infrastructure/config"
	"github.com/golang-jwt/jwt"
)

var secret []byte

// load config and extract secret
func init() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}
	secret = []byte(cfg.JWT.Secret)
}

func GenerateToken(userID string) (string, error) {

	//generate new token with claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"userID": userID,
			"exp":    time.Now().Add(time.Hour * 24).Unix(),
		},
	)

	// signing the token with secret
	tokenString, err := token.SignedString(secret)
	if err != nil {
		log.Fatalf("Error generating the token %v", err)
		return "", err
	}
	return tokenString, nil
}

// TokenClaims holds the extracted claims from a verified token
type TokenClaims struct {
	UserID string
}

func VerifyToken(tokenString string) (*TokenClaims, error) {
	// parse token and return secret
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	// return invalid token message if token is invalid
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	userID, ok := claims["userID"].(string)
	if !ok {
		return nil, fmt.Errorf("userID not found in token")
	}

	return &TokenClaims{
		UserID: userID,
	}, nil
}
