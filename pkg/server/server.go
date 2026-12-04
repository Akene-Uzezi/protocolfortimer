// Package server for protocol fortimer
package server

import "time"

type Server struct {
	addr         string
	writeTimeout time.Duration
	readTimeout  time.Duration
}

func New(addr string, writeTimeout, readTimeout time.Duration) *Server {
	return &Server{addr, writeTimeout, readTimeout}
}
