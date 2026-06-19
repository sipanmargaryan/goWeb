package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
)

type Config struct {
	Environment string
	Database    DatabaseConfig
	JWT         JWTConfig
}

type DatabaseConfig struct {
	Host string
	Port string
	User string
	Pass string
	Name string
}

type JWTConfig struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
}

func Load() *Config {

	privateKey, publicKey, err := loadJWTKeys(
		os.Getenv("Jwt_Private_Key"),
	)
	if err != nil {
		panic(err)
	}
	return &Config{
		Environment: os.Getenv("Environment"),
		Database: DatabaseConfig{
			Host: os.Getenv("DB_HOST"),
			Port: os.Getenv("DB_PORT"),
			User: os.Getenv("DB_USER"),
			Pass: os.Getenv("DB_PASS"),
			Name: os.Getenv("DB_NAME"),
		},
		JWT: JWTConfig{
			PrivateKey: privateKey,
			PublicKey:  publicKey,
		},
	}
}

func loadJWTKeys(privateKeyB64 string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(privateKeyB64)
	if err != nil {
		return nil, nil, fmt.Errorf("decode private key: %w", err)
	}

	block, _ := pem.Decode(keyBytes)

	if block == nil {
		return nil, nil, fmt.Errorf("invalid pem format")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)

	if err != nil {
		return nil, nil, fmt.Errorf("parse private key: %w", err)
	}

	return privateKey, &privateKey.PublicKey, nil
}
