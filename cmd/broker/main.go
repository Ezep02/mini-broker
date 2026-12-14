package main

import (
	"errors"
	"io"
	"log"
	"net"

	"github.com/Ezep02/mini-broker/internal/protocol"
)

func main() {

	var PORT string = "8080"

	ln, err := net.Listen("tcp", ":"+PORT)
	if err != nil {
		log.Fatalf("error starting server: %s", err.Error())
	}

	defer ln.Close()
	log.Printf("running on port :%s", PORT)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("error accepting connection: %s", err.Error())
			continue
		}

		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {

	defer conn.Close()

	for {
		frame, err := protocol.ReadFrame(conn)
		if err != nil {

			if errors.Is(err, io.EOF) {
				log.Printf("client is disconnected")
			}

			log.Printf("error reading incoming frames: %s", err.Error())
			break
		}

		if err := protocol.WriteFrame(conn, frame); err != nil {
			log.Printf("error writing frames: %s", err.Error())
			break
		}
	}
}
