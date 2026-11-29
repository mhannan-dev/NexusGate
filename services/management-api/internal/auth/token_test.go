package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func TestIssueAndVerifyToken(t *testing.T) {
	tokens := NewTokens(testSecret, 15*time.Minute)
	id := uuid.New()

	token, expires, err := tokens.Issue(id)
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Until(expires); d < 14*time.Minute || d > 15*time.Minute {
		t.Fatalf("expiry %v is not about 15 minutes away", d)
	}
	got, err := tokens.Verify(token)
	if err != nil || got != id {
		t.Fatalf("verify: got %v err %v, want %v", got, err, id)
	}
}

func TestVerifyRejectsExpiredToken(t *testing.T) {
	tokens := NewTokens(testSecret, time.Minute)
	tokens.now = func() time.Time { return time.Now().Add(-2 * time.Minute) }
	token, _, _ := tokens.Issue(uuid.New())

	tokens.now = time.Now
	if _, err := tokens.Verify(token); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	token, _, _ := NewTokens(testSecret, time.Minute).Issue(uuid.New())
	other := NewTokens([]byte("another-secret-another-secret-123"), time.Minute)
	if _, err := other.Verify(token); err == nil {
		t.Fatal("token signed with another secret accepted")
	}
}

func TestVerifyRejectsAlgNone(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Issuer: tokenIssuer, Audience: jwt.ClaimStrings{tokenAudience}, Subject: uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewTokens(testSecret, time.Minute).Verify(unsigned); err == nil {
		t.Fatal(`token with alg "none" accepted`)
	}
}

func TestVerifyRejectsWrongAudience(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Issuer: tokenIssuer, Audience: jwt.ClaimStrings{"someone-else"}, Subject: uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	signed, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(testSecret)
	if _, err := NewTokens(testSecret, time.Minute).Verify(signed); err == nil {
		t.Fatal("token for another audience accepted")
	}
}
