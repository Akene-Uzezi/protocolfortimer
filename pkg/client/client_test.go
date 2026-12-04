package client

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/Akene-Uzezi/protocolfortimer/pkg/protocol"
	"github.com/stretchr/testify/assert"
)

func TestSendWithNew(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer serverConn.Close()
		_, err := protocol.Decode(serverConn)
		assert.NoError(t, err)
		resp := &protocol.Message{
			Type:    protocol.Ping,
			Version: protocol.Version,
			Payload: nil,
		}
		err = protocol.Encode(serverConn, resp)
		assert.NoError(t, err)
	}()
	client := New(clientConn, 10*time.Second)
	msg := &protocol.Message{
		Type:    protocol.Ping,
		Version: protocol.Version,
		Payload: nil,
	}
	resp, err := client.Send(msg)
	assert.NoError(t, err)
	t.Log(resp)
}
