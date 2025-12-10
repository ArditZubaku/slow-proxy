# Slow Proxy

A simple proxy server that adds delay to network connections. Useful for testing how your code handles slow networks.

## What It Does

This proxy sits between a client and a server. When data flows through it, it adds a 1 second delay to every chunk of data. This makes the connection feel slow, even if everything else is fast.

## How It Works

```
Client                    Proxy                    Echo Server
  |                         |                            |
  |---connect:1337--------->|                            |
  |                         |---connect:8080------------>|
  |                         |                            |
  |---send data------------>|                            |
  |                         |---wait 1 second----------->|
  |                         |---forward data------------>|
  |                         |                            |
  |                         |<--"Hello World"------------|
  |                         |<--wait 1 second------------|
  |<--"Hello World"---------|                            |
  |                         |                            |
```

## The Parts

### Proxy Server (main.go)
- Listens on port 1337
- Forwards connections to the echo server on port 8080
- Uses "Link" objects to add delay

### Link (link/link.go)
- Acts like a pipe between two connections
- Adds a 1 second delay every time data passes through
- Data goes in one end, waits, then comes out the other end

### Echo Server (echo/server.go)
- Listens on port 8080
- Responds with "Hello World\n" to any connection
- Used for testing the proxy

## Data Flow

When you send data through the proxy:

1. **Client to Server (upstream)**
   ```
   Client -> Proxy Connection -> Upstream Link (1s delay) -> Echo Server
   ```

2. **Server to Client (downstream)**
   ```
   Echo Server -> Downstream Link (1s delay) -> Proxy Connection -> Client
   ```

Each direction has its own link, so data going both ways gets delayed.

## Running It

```bash
go run .
```

The proxy starts on port 1337 and the echo server starts on port 8080.

## Testing It

Connect to the proxy and send some data:

```bash
echo "test" | nc localhost 1337
```

You'll notice it takes about 1 second to get a response because of the delay.

## Why Use This?

- Test how your code handles slow networks
- See what happens when responses take time
- Debug timeout issues
- Learn how proxies work

## The Delay

Right now, the delay is hardcoded to 1 second (will make it configurable later).
Every chunk of data that goes through a Link waits 1 second before continuing. This means:
- Small messages: 1 second delay
- Large messages split into chunks: 1 second delay per chunk

The delay happens in both directions (client to server and server to client).

