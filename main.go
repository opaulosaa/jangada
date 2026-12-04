package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("accept: %v:", err)
			continue
		}
		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	req, err := parseRequest(reader)

	if err != nil {
		log.Println("parse from %s: %v", conn.RemoteAddr(), err)
		return
	}

	fmt.Printf("%q\n", req)

	body := fmt.Sprintf("you requested %s\n", req.Path)

	response := fmt.Sprintf(
		"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s",
		len(body), body,
	)

	if _, err := conn.Write([]byte(response)); err != nil {
		log.Printf("write to %s: %v", conn.RemoteAddr(), err)
	}

}
