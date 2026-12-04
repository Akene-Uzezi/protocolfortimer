// Package server for protocol fortimer
package server

import (
	"context"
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
	return nil
}
