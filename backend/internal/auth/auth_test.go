package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const secret = "unit-test-secret-that-is-long-enough-123"

func TestPasswordHashing(t *testing.T) {
	h, err := HashPassword("Demo@1234")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "Demo") || !strings.HasPrefix(h, "$2a$12$") {
		t.Fatalf("unexpected hash format: %s", h)
	}
	if !CheckPassword(h, "Demo@1234") || CheckPassword(h, "demo@1234") {
		t.Fatal("password check gives the wrong answer")
	}
}

func TestPasswordProblem(t *testing.T) {
	cases := map[string]bool{"Demo@1234": true, "short1A": false, "alllowercase1": false, "ALLUPPER1": false,
		"NoDigitsHere": false, strings.Repeat("Aa1", 25): false}
	for p, ok := range cases {
		if got := PasswordProblem(p) == ""; got != ok {
			t.Errorf("PasswordProblem(%q) accepted = %v, want %v", p, got, ok)
		}
	}
}

func TestTokenRoundTrip(t *testing.T) {
	tokens, user, session := NewTokens(secret), uuid.New(), uuid.New()
	raw, err := tokens.Issue(user, session, uuid.New(), RoleTeamMember, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	u, s, err := tokens.Verify(raw)
	if err != nil || u != user || s != session {
		t.Fatalf("got %v %v %v", u, s, err)
	}
}

func TestTokenRejected(t *testing.T) {
	tokens := NewTokens(secret)
	valid := Claims{SessionID: uuid.NewString(), RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer,
		Subject: uuid.NewString(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	sign := func(m jwt.SigningMethod, c Claims, key any) string {
		raw, err := jwt.NewWithClaims(m, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	expired, foreign, endless := valid, valid, valid
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	foreign.Issuer = "someone-else"
	endless.ExpiresAt = nil
	good := sign(jwt.SigningMethodHS256, valid, []byte(secret))
	if _, _, err := tokens.Verify(good); err != nil {
		t.Fatalf("control token should verify: %v", err)
	}
	for name, raw := range map[string]string{
		"garbage":         "not-a-token",
		"other secret":    sign(jwt.SigningMethodHS256, valid, []byte("another-secret-another-secret-another")),
		"alg none":        sign(jwt.SigningMethodNone, valid, jwt.UnsafeAllowNoneSignatureType),
		"other algorithm": sign(jwt.SigningMethodHS512, valid, []byte(secret)),
		"expired":         sign(jwt.SigningMethodHS256, expired, []byte(secret)),
		"no expiry":       sign(jwt.SigningMethodHS256, endless, []byte(secret)),
		"other issuer":    sign(jwt.SigningMethodHS256, foreign, []byte(secret)),
	} {
		if _, _, err := tokens.Verify(raw); err == nil {
			t.Errorf("%s: token was accepted", name)
		}
	}
}

func TestDefaultPermissions(t *testing.T) {
	for _, info := range Catalogue {
		if !DefaultPermissions(RoleOrgAdmin)[info.Key] {
			t.Errorf("organization admin lacks %s", info.Key)
		}
		if DefaultPermissions(RoleSuperAdmin)[info.Key] {
			t.Errorf("super admin must not hold tenant permission %s", info.Key)
		}
	}
	member := DefaultPermissions(RoleTeamMember)
	if !member[CommentCreate] || !member[AttachmentUpload] || member[TaskCreate] || member[TaskViewAll] || member[AuditView] {
		t.Errorf("unexpected team member defaults: %v", member)
	}
	member[TaskCreate] = true
	if DefaultPermissions(RoleTeamMember)[TaskCreate] {
		t.Error("changing one copy changed the defaults")
	}
}
