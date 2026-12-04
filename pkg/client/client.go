// Package client for protocol fortimer
package client

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/Akene-Uzezi/protocolfortimer/pkg/protocol"
)

type Client struct {
	conn    net.Conn
	timeout time.Duration
}

// New returns a new [Client]. to be used when there is a [net.Conn] already available
func New(c net.Conn, timeout time.Duration) *Client {
	return &Client{
		conn:    c,
		timeout: timeout,
	}
}

func Dial(ctx context.Context, timeout time.Duration, addr string) (*Client, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial error: %v", err)
	}
	return &Client{conn, timeout}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Send(msg *protocol.Message) (*protocol.Message, error) {
	return nil, nil
}
