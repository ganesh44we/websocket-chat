# Go WebSocket Chat

This project is a small real-time chat app built with Go and WebSockets. It was derived from the article workflow, but tightened up for a cleaner project structure, safer socket handling, and better client/server separation.

## What it does

- Opens a persistent WebSocket connection from the browser to the Go server
- Broadcasts chat messages to every connected client
- Replays recent message history when a new client joins
- Shows join/leave system messages
- Uses a terminal-style UI with a phosphor-green theme
- Keeps the app WebSocket-first, with no REST API layer

## Why this structure

The article’s core ideas are kept, but the project is organized to avoid common early WebSocket issues:

- one hub manages all sockets
- one read loop and one write loop per client
- bounded outbound queues for backpressure
- ping/pong keepalive for dead-connection cleanup
- origin validation to reduce cross-site WebSocket hijacking risk
- in-memory history with trimming to keep memory bounded

## Process

The application flow is:

1. A browser loads the static UI from the Go server.
2. The page opens a WebSocket connection to `/ws?user=<name>`.
3. The server upgrades the HTTP request to a WebSocket connection.
4. The client registers with the hub and starts read/write pumps.
5. Messages from any client are sent to the hub’s broadcast channel.
6. The hub snapshots the current client list and fans the message out.
7. The browser receives each message and renders it in the terminal UI.
8. If a client disconnects, the hub cleans it up and publishes a leave event.

## Folder Structure

```text
websocket-chat/
  go.mod
  Dockerfile
  README.md
  cmd/
    server/
      main.go
  internal/
    chat/
      hub.go
  web/
    index.html
    app.js
    styles.css
```

## Key Files

- [`cmd/server/main.go`](./cmd/server/main.go): starts the HTTP server, serves static assets, and handles the WebSocket upgrade.
- [`internal/chat/hub.go`](./internal/chat/hub.go): contains the hub, client lifecycle, message broadcasting, keepalive, and history handling.
- [`web/index.html`](./web/index.html): terminal-style chat interface.
- [`web/app.js`](./web/app.js): browser WebSocket client, reconnect logic, typing indicator, and rendering.
- [`web/styles.css`](./web/styles.css): full visual styling for the terminal aesthetic.

## Features

- Go WebSocket server using `gorilla/websocket`
- Broadcast chat messages to all connected users
- Join/leave system messages
- Recent message history replay for newcomers
- Ping/pong heartbeat
- Slow-client protection with bounded channels
- Origin checking during upgrade
- Compression enabled on the socket
- Message batching in the write loop for burst traffic

## Tools Used

### Runtime and Build

- Go 1.22
- `gorilla/websocket` for WebSocket transport
- JSON encoding and decoding for chat payloads
- Docker for containerized execution
- HTML, CSS, and vanilla JavaScript for the browser client

### Development and Delivery

- `apply_patch` for code edits
- shell commands for file inspection and packaging
- `zip` for exporting the project archive
- the Codex workspace environment for editing and verification

## Socket Efficiency Notes

This project is kept WebSocket-only. There are no external API calls and no HTTP JSON endpoints.

Efficiency choices:

- Broadcast payloads are marshaled once and reused
- The hub snapshots connected clients before fan-out so it does not hold locks during writes
- The client write loop batches queued messages into a single WebSocket frame when traffic spikes
- The websocket upgrader and connection enable compression
- The server trims history with a copy-on-trim strategy so the backing array does not grow forever

## Run It

You can run it either with Docker or with Go locally.

### Option 1: Docker

```bash
cd websocket-chat
docker build -t websocket-chat .
docker run --rm -p 8080:8080 websocket-chat
```

Then open:

```text
http://localhost:8080
```

### Option 2: Go locally

```bash
cd websocket-chat
go mod tidy
go run ./cmd/server
```

Then open:

```text
http://localhost:8080
```

If you want a different port:

```bash
go run ./cmd/server -addr :9090
```

If you want to allow a different origin in local development:

```bash
go run ./cmd/server -origin http://localhost:3000
```

## Usage

1. Open the app in your browser.
2. Enter a handle in the `Handle` field.
3. Type a message in `Transmission`.
4. Press `send` or hit `Enter`.
5. Open the app in another tab or browser to test broadcasting.

## Message Format

Outgoing chat messages are plain text from the browser.

Internally, the server wraps everything into JSON before sending it back to clients:

```json
{
  "type": "message",
  "user": "operator_07",
  "text": "hello",
  "timestamp": "2026-05-13T10:00:00Z"
}
```

System messages use:

```json
{
  "type": "system",
  "user": "",
  "text": "operator_07 joined the room",
  "timestamp": "2026-05-13T10:00:00Z"
}
```

## Security Notes

- The server validates the `Origin` header during WebSocket upgrade.
- The client uses `ws://` for local development; production should use `wss://`.
- Message size is capped on the server.
- The server keeps only a bounded message history in memory.

## Limits

- No persistence yet, so chat history disappears when the server restarts.
- No authentication or user accounts yet.
- No room system yet.
- `go.sum` is not checked in yet; it will be created after `go mod tidy`.

## Next Improvements

- add persistence with SQLite or a file-backed store
- add room names and room membership
- add usernames with authentication
- add unread counts and online presence
- add a health endpoint if deployment tooling needs one
- add tests for the hub and client lifecycle
