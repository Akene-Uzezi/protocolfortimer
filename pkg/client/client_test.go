package client

import (
	"context"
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
		Type:    protocol.Pong,
		Version: protocol.Version,
		Payload: nil,
	}
	resp, err := client.Send(msg)
	assert.NoError(t, err)
	t.Log(resp)
}

func TestSendWithDial(t *testing.T) {
	addr := ":8080"
	ctx := context.Background()
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", addr)
	assert.NoError(t, err)
	defer l.Close()
	var wg sync.WaitGroup
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	defer wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := l.Accept()
		assert.NoError(t, err)
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		_, err = protocol.Decode(conn)
		assert.NoError(t, err)
		resp := &protocol.Message{
			Type:    protocol.Pong,
			Version: protocol.Version,
			Payload: nil,
		}
		err = protocol.Encode(conn, resp)
		assert.NoError(t, err)
	}()
	client, err := Dial(ctx, 10*time.Second, addr)
	defer client.Close()
	msg := &protocol.Message{
		Type:    protocol.Ping,
		Version: protocol.Version,
		Payload: nil,
	}
	resp, err := client.Send(msg)
	assert.NoError(t, err)
	assert.Equal(t, protocol.Pong, resp.Type)
}
