package utils

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
)

const (
	jwtSecret     = "wjwnb666"
	tokenDuration = 24 * time.Hour
)

func HashPwd(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), 12)
	return string(hash), err
}
func GenerateJWT(name string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"name": name,
		"iat":  now.Unix(),
		"exp":  now.Add(tokenDuration).Unix(),
	})
	signedString, err := token.SignedString([]byte(jwtSecret))
	return signedString, err
}
func CheckPwd(hash, pwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
	return err == nil
}
func parseJWTClaims(token string) (jwt.MapClaims, error) {
	t, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := t.Claims.(jwt.MapClaims); ok && t.Valid {
		if _, ok := claims["exp"]; !ok {
			return nil, errors.New("token missing exp")
		}
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func ParseJWT(token string) (string, error) {
	claims, err := parseJWTClaims(token)
	if err != nil {
		return "", err
	}

	name, ok := claims["name"].(string)
	if !ok {
		return "", errors.ErrUnsupported
	}
	return name, nil
}

func TokenRemainingTTL(token string) (time.Duration, error) {
	claims, err := parseJWTClaims(token)
	if err != nil {
		return 0, err
	}

	var exp int64
	switch value := claims["exp"].(type) {
	case float64:
		exp = int64(value)
	case int64:
		exp = value
	case json.Number:
		exp, err = value.Int64()
		if err != nil {
			return 0, err
		}
	default:
		return 0, errors.New("invalid exp claim")
	}

	ttl := time.Until(time.Unix(exp, 0))
	if ttl <= 0 {
		return 0, errors.New("token expired")
	}
	return ttl, nil
}

func TokenBlacklistKey(token string) string {
	hash := sha256.Sum256([]byte(token))
	return fmt.Sprintf("auth:blacklist:%x", hash)
}
