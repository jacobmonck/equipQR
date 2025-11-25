package services

// Tokens is what auth flows return.
// Kept in the same package as AuthService so all impls can reuse it.
type Tokens struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}

// AuthService is an abstraction over auth logic.
// Concrete implementations (JWT, SSO-backed, etc.) live in other files
// in the same package.
type AuthService interface {
	RegisterLocal(email, password string) (*Tokens, *models.User, error)
	LoginLocal(email, password string) (*Tokens, *models.User, error)
	ResolveUserFromToken(tokenStr string) (*models.User, error)

	// later you could add:
	// LoginWithSSO(provider, code string) (*Tokens, *models.User, error)
}
