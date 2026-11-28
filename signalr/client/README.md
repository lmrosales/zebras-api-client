# SignalR Client

SignalR client for the osu! referee hub.

## Installation

```bash
go get github.com/lmrosales/zebras-api-client/signalr
```

## Usage

```go
import (
    "context"
    "log"
    "github.com/lmrosales/zebras-api-client/auth"
    "github.com/lmrosales/zebras-api-client/signalr"
)

// Get OAuth token
cfg := auth.NewConfig("client_id", "client_secret", "multiplayer.write_manage")
token, err := cfg.Token(ctx)

// Create and connect to SignalR client
client := signalr.New("https://spectator.ppy.sh", token)
err = client.Connect(ctx)

// Send a method call
err = client.SendMethod(ctx, "MakeRoom", request)

// Close connection
client.Close()
```

## License

BSD 2-Clause (see ../LICENSE)
