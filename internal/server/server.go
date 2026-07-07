package server

import (
	"asdf/tcp_to_http/internal/request"
	"asdf/tcp_to_http/internal/response"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"sync/atomic"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}
type Handler func(w io.Writer, req *request.Request) *HandlerError

type Server struct {
	listner   net.Listener
	isRunning atomic.Bool
}

func Serve(port int, handler Handler) (*Server, error) {
	address := ":" + strconv.Itoa(port)
	l, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal("Failed to open TCP connection", err)
		return nil, errors.New("Failed to open TCP connection")

	}

	server := &Server{
		listner: l,
	}

	go server.listen(handler)

	return server, nil

}

func (s *Server) Close() error {
	s.isRunning.Store(true)
	if s.listner != nil {
		s.listner.Close()
	}

	return nil
}

func (s *Server) listen(handler Handler) {
	for {
		conn, err := s.listner.Accept()
		if err != nil {
			if s.isRunning.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn, handler)
	}
}

func (s *Server) handle(conn net.Conn, handler Handler) {
	defer conn.Close()

	parsedRequest, err := request.RequestFromReader(bufio.NewReader(conn))
	if err != nil {
		log.Fatal("Failed to parse request")
	}

	var handlerBuffer bytes.Buffer
	handlerError := handler(&handlerBuffer, parsedRequest)
	if handlerError != nil {
		defaultHeaders := response.GetDefaultHeaders(len(handlerError.Message))
		err = response.WriteStatusLine(conn, handlerError.StatusCode)
		if err != nil {
			log.Fatal("Failed to write to conn")
		}
		err = response.WriteHeaders(conn, defaultHeaders)
		if err != nil {
			log.Fatal("Failed to write to conn")
		}
		conn.Write([]byte(fmt.Sprintf(handlerError.Message)))
	} else {
		defaultHeaders := response.GetDefaultHeaders(handlerBuffer.Len())
		err = response.WriteStatusLine(conn, response.OK)
		if err != nil {
			log.Fatal("Failed to write to conn")
		}
		err = response.WriteHeaders(conn, defaultHeaders)
		if err != nil {
			log.Fatal("Failed to write to conn")
		}
		conn.Write(handlerBuffer.Bytes())
	}
	return
}
