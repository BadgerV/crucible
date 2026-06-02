package sessioncookie

// TokenGenerator creates and validates session tokens.
type TokenGenerator struct{}

// Generate produces a new token and its hash.
func (TokenGenerator) Generate() (token, hash string, err error) {
	return GenerateToken()
}
