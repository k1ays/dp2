package server

import "sync"

type Server struct {
	Mu       sync.Mutex
	Data     map[string]string
	Requests int
}

func New() *Server {
	return &Server{
		Data: make(map[string]string),
	}
}
