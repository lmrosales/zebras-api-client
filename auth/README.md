# Auth Package

OAuth authentication for osu!web API.

## Installation

```bash
go get github.com/lmrosales/zebras-api-client/auth
```

## Usage

```go
cfg := auth.NewConfig("client_id", "client_secret", "multiplayer.write_manage")

// Client credentials grant
token, err := cfg.Token(ctx)

// Or exchange authorization code
token, err := cfg.ExchangeCodeForToken(ctx, code, redirectURI)
```

## Scopes

| Scope | Purpose |
|-------|---------|
| `multiplayer.write_manage` | Referee hub access |
| `chat.read` | Read chat messages |
| `chat.write` | Send messages |
| `chat.write_manage` | Join/leave channels |
