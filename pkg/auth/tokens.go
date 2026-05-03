package auth

import (
	"errors"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"time"
)

const (
	UserCtx                = "authorizedUser"
	AccessTokenHeaderName  = "Authorization"
	RefreshTokenHeaderName = "RefreshToken"

	signingKey      = "some key"
	refreshTokenTTL = 7 * 24 * time.Hour
	accessTokenTTL  = 10 * time.Hour
	//accessTokenTTL = 20 * time.Second
)

type Tokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type CustomStandardClaims struct {
	jwt.StandardClaims
	User any `json:"user"`
}

func GenerateTokens(user any) *Tokens {
	accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &CustomStandardClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(accessTokenTTL).Unix(),
			IssuedAt:  time.Now().Unix()},
		User: user,
	}).SignedString([]byte(signingKey))

	refreshToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &CustomStandardClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(refreshTokenTTL).Unix(),
			IssuedAt:  time.Now().Unix()},
		User: user,
	}).SignedString([]byte(signingKey))

	return &Tokens{
		accessToken,
		refreshToken,
	}
}

func GenerateAccessToken(user any) string {
	accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, &CustomStandardClaims{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(accessTokenTTL).Unix(),
			IssuedAt:  time.Now().Unix()},
		User: user,
	}).SignedString([]byte(signingKey))

	return accessToken
}

func ParseToken(accessToken string) (user any, err error) {
	token, err := jwt.ParseWithClaims(accessToken, &CustomStandardClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(signingKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("parsing jwt: %w", err)
	}

	claims, ok := token.Claims.(*CustomStandardClaims)
	if !ok || !token.Valid {
		return nil, errors.New("token claims are not of type *tokenClaims")
	}

	return claims.User, nil
}
