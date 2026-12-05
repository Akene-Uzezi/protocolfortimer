// Package server for protocol fortimer
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/Akene-Uzezi/protocolfortimer/pkg/protocol"
)

type Server struct {
	addr         string
	writeTimeout time.Duration
	readTimeout  time.Duration
}

func New(addr string, writeTimeout, readTimeout time.Duration) *Server {
	return &Server{addr, writeTimeout, readTimeout}
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen error: %v", err)
	}
	defer l.Close()
	log.Printf("server running on port %s", s.addr)
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			log.Printf("accept error: %v", err)
			select {
			case <-time.After(100 * time.Millisecond):
				continue
			case <-ctx.Done():
				return nil
			}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.handleConn(ctx, conn)
		}()
	}
}

func (s *Server) handleConn(ctx context.Context, c net.Conn) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Now()) })
	defer stop()
	for {
		_ = c.SetReadDeadline(time.Now().Add(s.readTimeout))
		if ctx.Err() != nil {
			return
		}
		msg, err := protocol.Decode(c)
		if err != nil {
			switch {
			case ctx.Err() != nil:
			case errors.Is(err, io.EOF):
			case errors.Is(err, os.ErrDeadlineExceeded):
				log.Printf(":%v deadline exceeded", err)
			default:
				log.Printf("decode error: %v", err)
			}
			return
		}
	}
}
