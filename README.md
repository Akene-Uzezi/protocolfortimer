# Protocol Fortimer

A custom binary protocol implementation in Go for time synchronization and messaging. This protocol provides a lightweight, efficient way to communicate between clients and servers with built-in message types for ping/pong, time requests, and acknowledgments.

## Features

- **Custom Binary Protocol**: Efficient binary encoding/decoding with magic bytes for message validation
- **Message Types**: Ping, Pong, Time, AckTime, and Unknown message types
- **Client & Server**: Ready-to-use client and server implementations
- **Timeout Handling**: Configurable read/write timeouts
- **Context Support**: Full context.Context integration for cancellation
- **Concurrent Handling**: Server handles multiple connections concurrently

## Protocol Specification

### Message Format

```
| Magic Bytes (4) | Version (1) | Type (1) | Payload Length (4) | Payload (variable) |
|-----------------|-------------|----------|-------------------|---------------------|
| 0x50 0x46 0x54 0x2A |     1      |    1-5   |      uint32       |      bytes          |
```

### Message Types

| Type | Value | Description |
|------|-------|-------------|
| Ping | 1     | Heartbeat request |
| Pong | 2     | Heartbeat response |
| Time | 3     | Time request |
| AckTime | 4  | Time response with payload |
| Unknown | 5  | Unknown/invalid command |

### Constants

- **Magic Bytes**: `0x50 0x46 0x54 0x2A` ("PFT*")
- **Version**: 1
- **Header Size**: 10 bytes
- **Max Payload**: 1 MB (1 << 20)

## Installation

```bash
go get github.com/Akene-Uzezi/protocolfortimer
```

## Usage

### Server

```go
package main

import (
	"context"
	"time"
	
	"github.com/Akene-Uzezi/protocolfortimer/pkg/server"
)

func main() {
	ctx := context.Background()
	srv := server.New(":8080", 5*time.Second, 5*time.Second)
	srv.ListenAndServe(ctx)
}
```

### Client

```go
package main

import (
	"context"
	"fmt"
	"time"
	
	"github.com/Akene-Uzezi/protocolfortimer/pkg/client"
	"github.com/Akene-Uzezi/protocolfortimer/pkg/protocol"
)

func main() {
	ctx := context.Background()
	
	// Dial with timeout
	c, err := client.Dial(ctx, 5*time.Second, "localhost:8080")
	if err != nil {
		panic(err)
	}
	defer c.Close()
	
	// Send a ping
	msg := &protocol.Message{
		Type:    protocol.Ping,
		Version: protocol.Version,
	}
	resp, err := c.Send(msg)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Response type: %v\n", resp.Type) // Should be Pong
}
```

## Project Structure

```
protocolfortimer/
├── pkg/
│   ├── protocol/     # Protocol encoding/decoding
│   ├── client/       # Client implementation
│   └── server/       # Server implementation
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

## Running Tests

```bash
go test ./...
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.