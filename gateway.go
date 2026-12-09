package claudegateway

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pkg/browser"
	"github.com/zalando/go-keyring"
	"golang.org/x/oauth2"
)

const (
	keyringService      = "claude-gateway"
	defaultExpiryBuffer = 10 * time.Minute
)

type Gateway struct {
	// Claude Apps Gateway URL
	URL string
	// token is a gateway-issued bearer token. When empty, the keychain cache or a browser sign-in is used
	token string
	// expiryBuffer is how long before the cached token expires that a new one is generated, defaults to 10 minutes
	expiryBuffer time.Duration
	// oauthConfig is the OAuth2 config used for the device authorization sign-in
	oauthConfig *oauth2.Config
}

type Token struct {
	Token   string    `json:"token"`
	Expires time.Time `json:"expires"`
}

// Option configures a Gateway.
type Option func(*Gateway)

// WithExpiryBuffer sets how long before a cached token expires that a new one is generated.
func WithExpiryBuffer(buffer time.Duration) Option {
	return func(g *Gateway) {
		g.expiryBuffer = buffer
	}
}

// WithToken uses a pre-issued gateway bearer token, skipping the keychain cache and browser sign-in.
func WithToken(token string) Option {
	return func(g *Gateway) {
		g.token = token
	}
}

// WithOAuthConfig overrides the OAuth2 config used for the device authorization sign-in.
func WithOAuthConfig(cfg *oauth2.Config) Option {
	return func(g *Gateway) {
		g.oauthConfig = cfg
	}
}

func New(url string, opts ...Option) *Gateway {
	g := &Gateway{
		URL:          url,
		expiryBuffer: defaultExpiryBuffer,
	}
	base := g.base()
	g.oauthConfig = &oauth2.Config{
		Endpoint: oauth2.Endpoint{
			DeviceAuthURL: base + "/oauth/device_authorization",
			TokenURL:      base + "/oauth/token",
			AuthStyle:     oauth2.AuthStyleInParams,
		},
	}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

func (g *Gateway) base() string {
	return strings.TrimRight(g.URL, "/")
}

// Token returns a valid gateway bearer token, from memory, the OS keychain, or a browser sign-in.
func (g *Gateway) Token(ctx context.Context) (string, error) {
	if g.token != "" {
		return g.token, nil
	}

	if token, ok := g.readCacheToken(); ok {
		g.token = token
		return token, nil
	}

	tok, err := g.oauth(ctx)
	if err != nil {
		return "", err
	}

	if err := g.writeCacheToken(tok); err != nil {
		return "", fmt.Errorf("caching token: %w", err)
	}
	g.token = tok.AccessToken
	return g.token, nil
}

func (g *Gateway) readCacheToken() (string, bool) {
	data, err := keyring.Get(keyringService, g.base())
	if err != nil {
		return "", false
	}

	var c Token
	if json.Unmarshal([]byte(data), &c) != nil || c.Token == "" {
		return "", false
	}
	if !c.Expires.IsZero() && time.Now().Add(g.expiryBuffer).After(c.Expires) {
		return "", false
	}
	return c.Token, true
}

func (g *Gateway) writeCacheToken(tok *oauth2.Token) error {
	data, err := json.Marshal(Token{Token: tok.AccessToken, Expires: tok.Expiry})
	if err != nil {
		return err
	}
	return keyring.Set(keyringService, g.base(), string(data))
}

// oauth runs the OAuth2 device authorization flow, opening the verification
// URL in the user's browser and polling until the token is issued.
func (g *Gateway) oauth(ctx context.Context) (*oauth2.Token, error) {
	dev, err := g.oauthConfig.DeviceAuth(ctx)
	if err != nil {
		return nil, fmt.Errorf("device authorization: %w", err)
	}

	verifyURL := dev.VerificationURIComplete
	if verifyURL == "" {
		verifyURL = dev.VerificationURI
	}
	if err := browser.OpenURL(verifyURL); err != nil || dev.VerificationURIComplete == "" {
		fmt.Fprintf(os.Stderr, "To sign in, open %s and enter code %s\n", dev.VerificationURI, dev.UserCode)
	}

	tok, err := g.oauthConfig.DeviceAccessToken(ctx, dev)
	if err != nil {
		return nil, fmt.Errorf("device access token: %w", err)
	}
	return tok, nil
}
