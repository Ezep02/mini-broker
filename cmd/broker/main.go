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
		message, err := protocol.ReadMessage(conn)
		if err != nil {
			if err := handleErrMessage(conn, err); err != nil {
				break
			}
			continue
		}

		if err := protocol.WriteMessage(conn, protocol.BrokerMessage{
			Type: protocol.Ok,
		}); err != nil {
			log.Printf("error writing response: %v", err)
			break
		}

		_ = message
	}
}

func handleErrMessage(conn net.Conn, e error) error {
	switch {
	case errors.Is(e, io.EOF):
		log.Printf("client disconnected")
		return e

	case errors.Is(e, protocol.ErrInvalidJSON),
		errors.Is(e, protocol.ErrUnknownType),
		errors.Is(e, protocol.ErrMissingTopic),
		errors.Is(e, protocol.ErrMissingPayload):

		return protocol.WriteMessage(conn, protocol.BrokerMessage{
			Type:  protocol.Err,
			Error: e.Error(),
		})

	default:
		log.Printf("error reading incoming frames: %v", e)
		return e
	}
}
