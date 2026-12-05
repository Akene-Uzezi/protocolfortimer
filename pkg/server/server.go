// Package server for protocol fortimer
package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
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
			handleConn(ctx, conn)
		}()
	}
}

func handleConn(ctx context.Context, c net.Conn)
