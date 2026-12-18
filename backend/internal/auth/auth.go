// Package auth holds password hashing, JWTs and the permission model.
package auth

import (
	"errors"
	"fmt"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost = 12
	issuer     = "projectsphere"
)

// HashPassword returns a bcrypt hash.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(h), err
}

// CheckPassword reports whether password matches hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash lets a login for an unknown email take as long as a real one, so
// response time does not reveal which emails exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("projectsphere-unknown-user"), bcryptCost)

// FakeCheck spends the time of a password check.
func FakeCheck(password string) { _ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password)) }

// PasswordProblem explains why a password is not acceptable, or returns "".
func PasswordProblem(p string) string {
	var upper, lower, digit bool
	for _, r := range p {
		upper = upper || unicode.IsUpper(r)
		lower = lower || unicode.IsLower(r)
		digit = digit || unicode.IsDigit(r)
	}
	switch {
	case len(p) < 8:
		return "Use at least 8 characters"
	case len(p) > 72: // bcrypt reads no more than 72 bytes
		return "Use at most 72 characters"
	case !upper || !lower || !digit:
		return "Include an upper-case letter, a lower-case letter and a number"
	}
	return ""
}

// Claims are the JWT contents. Role and tenant are informational: the server
// reloads both from the database and never authorizes from the token alone.
type Claims struct {
	SessionID string `json:"sid"`
	Role      string `json:"role"`
	TenantID  string `json:"tid,omitempty"`
	jwt.RegisteredClaims
}

// Tokens signs and verifies access tokens.
type Tokens struct{ secret []byte }

// NewTokens returns a signer for the given secret.
func NewTokens(secret string) *Tokens { return &Tokens{secret: []byte(secret)} }

// Issue signs a token for a session.
func (t *Tokens) Issue(userID, sessionID, tenantID uuid.UUID, role string, expires time.Time) (string, error) {
	c := Claims{
		SessionID: sessionID.String(),
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	if tenantID != uuid.Nil {
		c.TenantID = tenantID.String()
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}

// Verify checks signature, algorithm, issuer and expiry, and returns user and session ids.
func (t *Tokens) Verify(raw string) (userID, sessionID uuid.UUID, err error) {
	var c Claims
	_, err = jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithExpirationRequired())
	if err != nil {
		return uuid.Nil, uuid.Nil, fmt.Errorf("verify token: %w", err)
	}
	userID, err1 := uuid.Parse(c.Subject)
	sessionID, err2 := uuid.Parse(c.SessionID)
	return userID, sessionID, errors.Join(err1, err2)
}
