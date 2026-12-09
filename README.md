# claude-gateway

A Go package for getting OAuth tokens from a [Claude apps gateway](https://code.claude.com/docs/en/claude-apps-gateway).

Anthropic doesn't provide a Go package for signing in through a Claude apps gateway. This package runs the gateway's OAuth device sign-in and opens the user's browser to approve it. It caches the token in the OS keychain, so later calls reuse it until it's close to expiring.

```sh
go get github.com/maxcraig112/claude-gateway
```

## Examples

### Get a token

```go
gw := claudegateway.New("https://claude-gateway.internal.example.com")

token, err := gw.Token(ctx)
if err != nil {
    log.Fatal(err)
}

req.Header.Set("Authorization", "Bearer "+token)
```

The first call opens a browser to sign in. Later calls return the cached token from the keychain.

### Refresh earlier

By default a new token is fetched when the cached one is within 10 minutes of expiring.

```go
gw := claudegateway.New(url, claudegateway.WithExpiryBuffer(30*time.Minute))
```

### With the Anthropic Go SDK

```go
gatewayURL := "https://claude-gateway.internal.example.com"

token, err := claudegateway.New(gatewayURL).Token(ctx)
if err != nil {
    log.Fatal(err)
}

client := anthropic.NewClient(
    option.WithBaseURL(gatewayURL),
    option.WithAuthToken(token),
)

resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
    Model:     "claude-opus-5-5",
    MaxTokens: 1024,
    Messages: []anthropic.MessageParam{
        anthropic.NewUserMessage(anthropic.NewTextBlock("Hello, Claude")),
    },
})
```

Imports: `github.com/anthropics/anthropic-sdk-go/v2` and `github.com/anthropics/anthropic-sdk-go/v2/option`. The SDK needs Go 1.25 or later.

### Custom OAuth settings

Override the endpoints or client settings used for sign-in.

```go
gw := claudegateway.New(url, claudegateway.WithOAuthConfig(&oauth2.Config{
    Endpoint: oauth2.Endpoint{
        DeviceAuthURL: url + "/oauth/device_authorization",
        TokenURL:      url + "/oauth/token",
        AuthStyle:     oauth2.AuthStyleInParams,
    },
}))
```

## Testing

The integration test signs in to a local gateway running in Docker. It uses [Dex](https://dexidp.io) as a stand-in identity provider and Postgres as the gateway's database.

```sh
make up           # start the local gateway, Dex and Postgres
make integration  # opens a browser: sign in as admin@example.com / password
make down         # stop everything
```
