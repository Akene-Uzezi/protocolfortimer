// Package client for protocol fortimer
package client

import (
	"net"
	"time"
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

func Dial() (*Client, error) {}
