package server

import (
	"errors"
	"log"
	"net"
	"strconv"
)

type Server struct {
	listner   net.Listener
	isRunning bool
}

func Serve(port int) (*Server, error) {
	address := ":" + strconv.Itoa(port)
	l, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Failed to open TCP connection", err)
		return nil, errors.New("Failed to open TCP connection")

	}

	server := &Server{
		listner:   l,
		isRunning: true,
	}

	go func(s *Server) {
		s.listen()
	}(server)

	return server, nil

}

func (s *Server) Close() error {
	if !s.isRunning {
		return errors.New("Server is already closed")
	}

	s.isRunning = false

	s.Close()

	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listner.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go func(c net.Conn) {
			s.handle(c)
		}(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	_, err := conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 13\r\n\r\nHello World!"))
	if err != nil {
		log.Fatal("Failed to write to conn")
	}
	conn.Close()

}
