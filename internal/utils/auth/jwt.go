package auth

import "time"

var (
	JWTSecret      = []byte("super-secret-change-me")
	AccessTokenTTL = 24 * time.Hour
)

