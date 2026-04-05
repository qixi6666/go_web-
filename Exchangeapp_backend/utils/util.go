package utils

import (
	"errors"

	"github.com/dgrijalva/jwt-go"
	"golang.org/x/crypto/bcrypt"
)

func HashPwd(pwd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), 12)
	return string(hash), err
}
func GenerateJWT(name string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"name": name,
	})
	signedString, err := token.SignedString([]byte("wjwnb666"))
	return signedString, err
}
func CheckPwd(hash, pwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
	return err == nil
}
func ParseJWT(token string) (string, error) {
	t, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("sorry")
		}
		return []byte("wjwnb666"), nil
	})
	if err != nil {
		return "", nil
	}
	if claims, ok := t.Claims.(jwt.MapClaims); ok && t.Valid {
		name, ok := claims["name"].(string)
		if !ok {
			return "", errors.ErrUnsupported
		}
		return name, nil
	}
	return "", nil
}
