package main

import (
	"log"
	"net"

	"github.com/Ezep02/mini-broker/internal/protocol"
)

func main() {

	var PORT string = "8080"

	ln, err := net.Listen("tcp", ":"+PORT)
	if err != nil {
		log.Fatalf("error starting server: %s", err.Error())
		return
	}

	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatalf("error accepting connection: %s", err.Error())
			return
		}

		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {

	defer conn.Close()

	for {
		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			log.Fatalf("error reading incoming frames: %s", err.Error())
			break
		}

	}

}
