//go:build integration

package claudegateway

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

// TestTokenAgainstLocalGateway signs in to the gateway from docker-compose.yml.
// It opens a browser: sign in as admin@example.com / password and approve the code.
//
//	make up
//	make integration
func TestTokenAgainstLocalGateway(t *testing.T) {
	url := os.Getenv("CLAUDE_GATEWAY_URL")
	if url == "" {
		url = "http://localhost:8080"
	}

	g := New(url, WithExpiryBuffer(time.Minute))
	_ = keyring.Delete(keyringService, g.base())
	t.Cleanup(func() { _ = keyring.Delete(keyringService, g.base()) })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	token, err := g.Token(ctx)
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if token == "" {
		t.Fatal("Token returned empty token")
	}

	// A fresh Gateway should read the token back from the keychain without signing in again.
	cached, ok := New(url, WithExpiryBuffer(time.Minute)).readCacheToken()
	if !ok {
		t.Fatal("token was not cached in the keychain")
	}
	if cached != token {
		t.Fatal("cached token does not match issued token")
	}
}
