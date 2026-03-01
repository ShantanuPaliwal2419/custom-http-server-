package main

import (
	"fmt"
	"log"
	"net"
)

func handlerConnection(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Received: %s\n", string(buf[:n]))
	const response = "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 5\r\n\r\nHello"
	w, err := conn.Write([]byte(response))
	if err != nil {
		log.Println(err)
	}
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
