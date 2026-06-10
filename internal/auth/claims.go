package auth

import "github.com/golang-jwt/jwt/v5"

type AccessClaims struct {
	UserID uint   `json:"uid"`
	Email  string `json:"email"`

	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID uint `json:"uid"`

	jwt.RegisteredClaims
}
