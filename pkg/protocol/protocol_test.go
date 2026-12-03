package protocol

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncode(t *testing.T) {
	var b bytes.Buffer
	msg := &Message{
		Type:    Ping,
		Version: Version,
		Payload: nil,
	}
	err := Encode(&b, msg)
	assert.NoError(t, err)
	t.Log(b.String())
}

func TestEncodeWithPayload(t *testing.T) {
	var b bytes.Buffer
	msg := &Message{
		Type:    Ping,
		Version: Version,
		Payload: []byte("This is the test encoding"),
	}
	err := Encode(&b, msg)
	assert.NoError(t, err)
	t.Log(b.String())
}

func TestEncodingWithHugePayload(t *testing.T) {
	var b bytes.Buffer
	long := strings.Repeat("a", 2<<20)
	msg := &Message{
		Type:    Ping,
		Version: Version,
		Payload: []byte(long),
	}
	err := Encode(&b, msg)
	assert.Equal(t, ErrPayloadTooLarge, err)
}

func TestDecode(t *testing.T) {
	var b bytes.Buffer
	msg := &Message{
		Type:    Ping,
		Version: Version,
		Payload: nil,
	}
	err := Encode(&b, msg)
	assert.NoError(t, err)
	resp, err := Decode(&b)
	assert.NoError(t, err)
	assert.Equal(t, Ping, resp.Type)
}

func TestDecodeWithPayload(t *testing.T) {
	var b bytes.Buffer
	msg := &Message{
		Type:    Ping,
		Version: Version,
		Payload: []byte("testing"),
	}

	err := Encode(&b, msg)
	resp, err := Decode(&b)
	assert.NoError(t, err)
	assert.Equal(t, Ping, resp.Type)
	assert.Equal(t, "testing", string(msg.Payload))
}
