package server

import (
	"asdf/tcp_to_http/internal/response"
	"errors"
	"log"
	"net"
	"strconv"
	"sync/atomic"
)

type Server struct {
	listner   net.Listener
	isRunning atomic.Bool
}

func Serve(port int) (*Server, error) {
	address := ":" + strconv.Itoa(port)
	l, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Failed to open TCP connection", err)
		return nil, errors.New("Failed to open TCP connection")

	}

	server := &Server{
		listner: l,
	}

	go server.listen()

	return server, nil

}

func (s *Server) Close() error {
	s.isRunning.Store(true)
	if s.listner != nil {
		s.listner.Close()
	}

	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listner.Accept()
		if err != nil {
			if s.isRunning.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	defaultHeaders := response.GetDefaultHeaders(0)
	err := response.WriteStatusLine(conn, response.OK)
	if err != nil {
		log.Fatal("Failed to write to conn")
	}
	err = response.WriteHeaders(conn, defaultHeaders)
	if err != nil {
		log.Fatal("Failed to write to conn")
	}
	return
}
