package main

import (
	"fmt"
	"log"
	"net"
)

func main () {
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

func handleConnection(conn net.Conn){
	defer conn.Close()
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)

	if err != nil{
		log.Println("read from %s: %v", conn.RemoteAddr(), err)
		return
	}

	fmt.Printf("%q\n", buf[:n])
}