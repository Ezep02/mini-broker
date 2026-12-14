package main

import (
	"log"
	"net"

	"github.com/Ezep02/mini-broker/internal/protocol"
)

func main() {

	var PORT string = "8080"

	conn, err := net.Dial("tcp", ":"+PORT)
	if err != nil {
		log.Fatalf("error connecting tpc server: %s", err.Error())
		return
	}

	defer conn.Close()

	payload := []string{"Mensaje de prueba 1", "Mensaje de prueba 2"}

	for _, val := range payload {
		if err := protocol.WriteFrame(conn, []byte(val)); err != nil {
			log.Fatalf("error writing to tcp server: %s", err.Error())
		}

		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			log.Fatalf("error reading frame from tcp server: %s", err.Error())
		}

		log.Printf("Incoming message: %s", frame)
	}
}
