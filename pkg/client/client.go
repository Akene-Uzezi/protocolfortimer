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
