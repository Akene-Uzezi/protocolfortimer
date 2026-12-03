// Package protocol for protocol fortimer
package protocol

const (
	m1         = 0x50
	m2         = 0x46
	m3         = 0x54
	m4         = 0x2A
	headerSize = 10
	maxPayload = 1 << 20
	Version    = 1
)

type MsgType uint8

const (
	Ping MsgType = iota + 1
	Pong
	Time
	AckTime
)
