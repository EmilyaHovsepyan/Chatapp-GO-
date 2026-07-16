# Go WebSocket Chat

A minimal real-time chat app built with Go and [gorilla/websocket](https://github.com/gorilla/websocket). Clients connect over a WebSocket, and every message is broadcast to all connected clients. Each client is assigned a unique ID on connect, which the frontend uses to distinguish "my" messages from everyone else's.

## Features

- Real-time messaging over a single WebSocket connection per client
- Broadcast to all connected clients
- Per-client unique ID, assigned on connect and sent to the browser as a "first" message
- Simple, dependency-free frontend (single HTML file, no build step)
- Concurrent-safe client registry using a `sync.Mutex`

## How it works

1. When a browser connects to `/test`, the server upgrades the connection to a WebSocket, assigns it a new incrementing `id`, and registers it in a shared `clients` map.
2. The server immediately sends a `{"first": true, "id": <id>}` message so the client knows its own ID.
3. Each client runs two goroutines:
   - `readfromfront` — reads incoming messages from that client's socket, tags them with the sender's ID, and broadcasts them to every connected client's `send` channel.
   - `sendtofront` — reads from that client's `send` channel and writes the message out to its own socket.
4. The frontend compares the `id` on each incoming message to its own stored `myID` to decide whether to render the bubble on the right (own message) or left (someone else's).

## Project structure

```
.
├── main.go      # WebSocket server: connection handling, broadcast logic
└── ws.html      # Frontend chat UI (served at /pus)
```

## Requirements

- Go 1.18+
- [gorilla/websocket](https://github.com/gorilla/websocket)

## Setup

```bash
go mod init chat-app
go get github.com/gorilla/websocket
go run main.go
```

The server listens on `:8080`.

## Usage

1. Start the server: `go run main.go`
2. Open `http://localhost:8080/pus` in a browser to load the chat UI.
3. Open it in multiple tabs/windows (or on different devices on the same network) to simulate multiple users.
4. Type a message and hit Enter or click Send — it will appear on the right for the sender and on the left for everyone else.

## Endpoints

| Route   | Description                          |
|---------|---------------------------------------|
| `/test` | WebSocket endpoint used by the chat UI |
| `/pus`  | Serves the `ws.html` chat page        |

## Message format

Messages sent from server to client are JSON-encoded:

```json
{ "first": false, "id": 3, "text": "hello!" }
```

- `first`: `true` only for the initial ID-assignment message, `false` for all chat messages
- `id`: the ID of the client that sent the message
- `text`: the message content
