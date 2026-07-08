package main

import (
	"asdf/tcp_to_http/internal/headers"
	"asdf/tcp_to_http/internal/request"
	"asdf/tcp_to_http/internal/response"
	"asdf/tcp_to_http/internal/server"
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const port = 42069

func handler(w *response.Writer, req *request.Request) {
	switch {
	case req.RequestLine.RequestTarget == "/yourproblem":
		responseBody := []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)

		w.WriteStatusLine(response.BAD_REQUEST)

		headers := headers.Headers{}
		headers.Set("Content-Length", fmt.Sprintf("%d", len(responseBody)))
		headers.Set("Content-Type", "text/html")
		w.WriteHeaders(headers)

		w.WriteBody(responseBody)
		return
	case req.RequestLine.RequestTarget == "/myproblem":
		responseBody := []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>>`)

		w.WriteStatusLine(response.INTERNAL_SERVER_ERROR)

		headers := headers.Headers{}
		headers.Set("Content-Length", fmt.Sprintf("%d", len(responseBody)))
		headers.Set("Content-Type", "text/html")
		w.WriteHeaders(headers)

		w.WriteBody(responseBody)
		return
	case strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/html"):
		w.WriteStatusLine(response.OK)

		responseHeaders := headers.Headers{}
		responseHeaders.Set("Content-Type", "text/plain")
		responseHeaders.Set("Transfer-Encoding", "chunked")
		responseHeaders.Set("Trailer", "X-Content-SHA256")
		responseHeaders.Set("Trailer", "X-Content-Length")
		w.WriteHeaders(responseHeaders)

		res, err := http.Get("https://httpbin.org/html")
		if err != nil {
			log.Fatal(err)
		}
		body := []byte{}
		for {
			chunk := make([]byte, 1024, 1024)
			n, err := res.Body.Read(chunk)

			if n == 0 || err != nil {
				fmt.Print(err)
				break
			}
			body = append(body, chunk[:n]...)
			w.WriteChunkedBody(chunk)
		}

		trailers := headers.Headers{}
		trailers.Set("X-Content-SHA256", fmt.Sprintf("%x", sha256.Sum256(body)))
		trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(body)))
		w.WriteTrailers(trailers)
		return
	case strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/"):
		w.WriteStatusLine(response.OK)

		headers := headers.Headers{}
		headers.Set("Content-Type", "text/plain")
		headers.Set("Transfer-Encoding", "chunked")
		w.WriteHeaders(headers)

		trimmedPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
		res, err := http.Get("https://httpbin.org/" + trimmedPath)
		if err != nil {
			log.Fatal(err)
		}
		for {
			chunk := make([]byte, 1024, 1024)
			n, err := res.Body.Read(chunk)

			if n == 0 || err != nil {
				fmt.Print(err)
				break
			}
			w.WriteChunkedBody(chunk)
		}
		w.WriteChunkedBodyDone()
		return
	case req.RequestLine.RequestTarget == "/video":
		responseBody, err := os.ReadFile("./assets/vim.mp4")
		if err != nil {
			log.Fatal(err)
		}

		w.WriteStatusLine(response.OK)

		headers := headers.Headers{}
		headers.Set("Content-Length", fmt.Sprintf("%d", len(responseBody)))
		headers.Set("Content-Type", "video/mp4")
		w.WriteHeaders(headers)

		w.WriteBody(responseBody)
		return
	default:
		responseBody := []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)

		w.WriteStatusLine(response.OK)

		headers := headers.Headers{}
		headers.Set("Content-Length", fmt.Sprintf("%d", len(responseBody)))
		headers.Set("Content-Type", "text/html")
		w.WriteHeaders(headers)

		w.WriteBody(responseBody)
		return

	}

}

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
