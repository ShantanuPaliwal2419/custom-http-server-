package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

// Define a type for the handler function
type Handler func(net.Conn)

// Define a type for middleware functions
type Middleware func(Handler) Handler

// Example middleware that logs the request
func logingMiddleware(next Handler) Handler {
	return func(conn net.Conn) {
		fmt.Println("Request started")

		next(conn)

		fmt.Println("Request ended")
	}
}

// Chain multiple middlewares together
func chain(h Handler, middlewares ...Middleware) Handler {
	wrraped := h
	for i := len(middlewares) - 1; i >= 0; i-- {
		wrraped = middlewares[i](wrraped)
	}
	return wrraped
}
func handlerConnection(conn net.Conn) {
	defer conn.Close()
	// Read the incoming request
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Received: %s\n", string(buf[:n]))

	if err != nil {
		log.Println(err)
	}
	requestStr := string(buf[:n])
	lines := strings.Split(requestStr, "\r\n")
	requestLine := lines[0]
	parts := strings.Split(requestLine, " ")
	path := parts[1]
	// Parsing headers
	headers := make(map[string]string)
	for i := 1; i < len(lines); i++ {
		if lines[i] == "" {
			break
		}
		headerParts := strings.SplitN(lines[i], ":", 2)
		if len(headerParts) == 2 {
			headers[strings.TrimSpace(headerParts[0])] = strings.TrimSpace(headerParts[1])
		}
	}
	fmt.Printf("Headers: %v\n", headers)
	var body string
	var statusLine string
	//POST Method handling
	method := parts[0]
	if method == "POST" {
		extracts := strings.SplitN(requestStr, "\r\n\r\n", 2)
		extractedbody := extracts[1]
		fmt.Println(extractedbody)
	}
	// Dynamic response based on path
	if path == "/" {
		body = "Home Page"
		statusLine = "HTTP/1.1 200 OK"
	} else if path == "/health" {
		body = "OK"
		statusLine = "HTTP/1.1 200 OK"
	} else {
		body = "Not Found"
		statusLine = "HTTP/1.1 404 Not Found"
	}
	// Constructing the HTTP response
	const responseTemplate = "%s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s"
	response := fmt.Sprintf(responseTemplate, statusLine, len(body), body)
	// Send the response back to the client
	w, err := conn.Write([]byte(response))
	if err != nil {
		log.Println(err)
	}

	fmt.Printf("Method: %s, Path: %s\n", parts[0], parts[1])
	fmt.Printf("Sent response of %d bytes\n", w)
}
func main() {
	fmt.Println("Hello, World!")
	// Start a TCP server
	ln, err := net.Listen("tcp", ":8080")
	wrapped := chain(handlerConnection, logingMiddleware)

	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	// Accept incoming connections
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		// Handle the connection in a new goroutine
		go wrapped(conn)
	}

}
