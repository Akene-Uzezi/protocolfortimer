// Package protocol for protocol fortimer
package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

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

var (
	ErrPayloadTooLarge = errors.New("payload too large")
	ErrUnkownVersion   = errors.New("unknown version")
)

type Message struct {
	Type    MsgType
	Version uint8
	Payload []byte
}

func Encode(w io.Writer, msg *Message) error {
	if len(msg.Payload) > maxPayload {
		return ErrPayloadTooLarge
	}
	if msg.Version != Version {
		return ErrUnkownVersion
	}
	headerbuf := make([]byte, headerSize+len(msg.Payload))
	headerbuf[0] = m1
	headerbuf[1] = m2
	headerbuf[2] = m3
	headerbuf[3] = m4
	headerbuf[4] = Version
	headerbuf[5] = uint8(msg.Type)
	binary.BigEndian.PutUint32(headerbuf[6:headerSize], uint32(len(msg.Payload)))
	copy(headerbuf[headerSize:], msg.Payload)

	_, err := w.Write(headerbuf)
	return err
}
