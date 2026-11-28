# Web API Client

osu!web API v2 client.

## Installation

```bash
go get github.com/lmrosales/zebras-api-client/webapi
```

## Usage

```go
import (
    "context"
    "log"
    "github.com/lmrosales/zebras-api-client/auth"
    "github.com/lmrosales/zebras-api-client/webapi"
)

// Get OAuth token
cfg := auth.NewConfig("client_id", "client_secret", "public")
token, err := cfg.Token(ctx)

// Create API client
client := webapi.New(token)

// Get a user
user, err := client.GetUser(ctx, 123)
if err != nil {
    log.Fatal(err)
}

// Look up a beatmap
beatmap, err := client.LookupBeatmap(ctx, map[string]string{"id": "12345"})
```

## Available Methods

- `GetUser(ctx, userID)` - Get user by ID
- `GetUserByUsername(ctx, username)` - Get user by username
- `LookupBeatmap(ctx, opts)` - Look up beatmap by ID, checksum, or filename
- `GetBeatmap(ctx, beatmapID)` - Get beatmap details
- `GetRooms(ctx, opts)` - List multiplayer rooms
- `GetRoom(ctx, roomID)` - Get room details
- `GetRoomEvents(ctx, roomID, opts)` - Get room events
- `GetChannels(ctx)` - List chat channels
- `GetChannel(ctx, channelID)` - Get chat channel details
- `GetChannelMessages(ctx, channelID, limit, since)` - Get chat messages

## License

BSD 2-Clause (see ../LICENSE)
