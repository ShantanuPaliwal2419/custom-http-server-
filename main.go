package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

func handlerConnection(conn net.Conn) {
	defer conn.Close()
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
	var body string
	var statusLine string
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
	const responseTemplate = "%s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s"
	response := fmt.Sprintf(responseTemplate, statusLine, len(body), body)
	w, err := conn.Write([]byte(response))
	if err != nil {
		log.Println(err)
	}
	fmt.Printf("Method: %s, Path: %s\n", parts[0], parts[1])
	fmt.Printf("Sent response of %d bytes\n", w)
}
func main() {
	fmt.Println("Hello, World!")
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}

		go handlerConnection(conn)
	}

}
