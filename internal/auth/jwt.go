package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"goWeb/internal/apperrors"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 30 * 24 * time.Hour
	issuer          = "go-web"
	accessSubject   = "access"
	refreshSubject  = "refresh"
)

func (service *authService) GenerateTokenPair(
	userID uint,
	email string,
) (*GeneratedTokens, error) {

	accessToken, err := service.generateAccessToken(
		userID,
		email,
	)

	if err != nil {
		return nil, err
	}

	refreshToken, refreshJTI, err := service.generateRefreshToken(
		userID,
	)

	if err != nil {
		return nil, err
	}

	return &GeneratedTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		RefreshJTI:   refreshJTI,
	}, nil
}

func (service *authService) generateAccessToken(
	userID uint,
	email string,
) (string, error) {

	now := time.Now()

	claims := AccessClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   accessSubject,
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodRS256,
		claims,
	)

	return token.SignedString(
		service.config.JWT.PrivateKey,
	)
}

func (service *authService) generateRefreshToken(
	userID uint,
) (string, string, error) {

	now := time.Now()

	jti := uuid.NewString()

	claims := RefreshClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   refreshSubject,
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(refreshTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodRS256,
		claims,
	)

	tokenString, err := token.SignedString(
		service.config.JWT.PrivateKey,
	)

	if err != nil {
		return "", "", err
	}

	return tokenString, jti, nil
}

func (service *authService) ValidateAccessToken(
	tokenString string,
) (*AccessClaims, error) {

	token, err := jwt.ParseWithClaims(
		tokenString,
		&AccessClaims{},
		func(token *jwt.Token) (interface{}, error) {

			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, apperrors.ErrUnauthorized
			}

			return service.config.JWT.PublicKey, nil
		},
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, apperrors.ErrUnauthorized
	}
	if claims.Subject != accessSubject {
		return nil, apperrors.ErrUnauthorized
	}

	return claims, nil
}

func (service *authService) ValidateRefreshToken(
	tokenString string,
) (*RefreshClaims, error) {

	token, err := jwt.ParseWithClaims(
		tokenString,
		&RefreshClaims{},
		func(token *jwt.Token) (interface{}, error) {

			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, apperrors.ErrUnauthorized
			}

			return service.config.JWT.PublicKey, nil
		},
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, apperrors.ErrUnauthorized
	}
	if claims.Subject != refreshSubject {
		return nil, apperrors.ErrUnauthorized
	}

	return claims, nil
}
