package protocol

import (
	"bytes"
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
}
