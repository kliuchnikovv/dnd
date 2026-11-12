package auth

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/idtoken"
)

// Verifier checks a Google ID token and extracts the identity. Interface — so
// tests and DEV_AUTH don't hit the network.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (Identity, error)
}

type googleVerifier struct {
	validator *idtoken.Validator
	// clientIDs — allowed audiences. There are several because Google puts a
	// DIFFERENT client in aud on different platforms: native iOS login gives
	// aud=iOS-client, web/backend pattern — web-client, Android — its own.
	// A token passes if its aud matches any of the declared ones.
	clientIDs []string
}

// ParseClientIDs parses the client-id list from a single env string (comma-separated):
// spaces are trimmed, empty entries are discarded. Empty input — empty list.
func ParseClientIDs(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if id := strings.TrimSpace(part); id != "" {
			out = append(out, id)
		}
	}
	return out
}

// NewGoogleVerifier — production verification against accounts.google.com. A token
// is accepted if its audience matches one of the clientIDs. Empty list — error:
// without a declared audience there's nothing to verify against (any valid Google
// token would pass).
func NewGoogleVerifier(ctx context.Context, clientIDs []string) (Verifier, error) {
	if len(clientIDs) == 0 {
		return nil, fmt.Errorf("auth: at least one Google client id is required")
	}
	v, err := idtoken.NewValidator(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: idtoken validator: %w", err)
	}
	return &googleVerifier{validator: v, clientIDs: clientIDs}, nil
}

func (g *googleVerifier) Verify(ctx context.Context, idToken string) (Identity, error) {
	// Try each declared audience: Validate checks signature/issuer/expiry AND
	// aud matching the passed id. The validator caches Google keys, so repeating
	// for two or three client ids is cheap (no extra network calls).
	var lastErr error
	for _, id := range g.clientIDs {
		p, err := g.validator.Validate(ctx, idToken, id)
		if err != nil {
			lastErr = err
			continue
		}
		return Identity{
			Sub:     p.Subject,
			Email:   str(p.Claims["email"]),
			Name:    str(p.Claims["name"]),
			Picture: str(p.Claims["picture"]),
		}, nil
	}
	return Identity{}, fmt.Errorf("auth: id-token failed all audiences: %w", lastErr)
}

func str(v any) string { s, _ := v.(string); return s }

// FakeVerifier — deterministic verifier for tests and DEV_AUTH.
type FakeVerifier struct {
	ID  Identity
	Err error
}

func (f *FakeVerifier) Verify(context.Context, string) (Identity, error) {
	if f.Err != nil {
		return Identity{}, f.Err
	}
	return f.ID, nil
}
