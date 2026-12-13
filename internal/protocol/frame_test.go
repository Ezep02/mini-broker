package protocol_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/Ezep02/mini-broker/internal/protocol"
)

func TestWriteFrame(t *testing.T) {

	// 1. preparar un bytes.Buffer
	var b bytes.Buffer

	payload := []byte("hola")

	// 2. llamar a WriteFrame y verificar el error
	if err := protocol.WriteFrame(&b, payload); err != nil {
		t.Fatalf("error writing frame %s", err.Error())
	}

	// 3. comparar buf.Bytes() con lo esperado
	want := []byte{0, 0, 0, 4, 'h', 'o', 'l', 'a'}
	if !bytes.Equal(want, b.Bytes()) {
		t.Fatalf("got %v, want %v", b.Bytes(), want)
	}
}

func TestReadFrameRoundTrip(t *testing.T) {
	// 1. un bytes.Buffer
	var b bytes.Buffer

	payload := []string{"hola", "go"}

	for _, val := range payload {
		if err := protocol.WriteFrame(&b, []byte(val)); err != nil {
			t.Fatalf("error writing frame %s", err.Error())
		}
	}

	// 3. ReadFrame: esperás "hola"
	for _, val := range payload {
		frame, err := protocol.ReadFrame(&b)
		if err != nil {
			t.Fatalf("error reading frame %s", err.Error())
		}

		if !bytes.Equal([]byte(val), frame) {
			t.Fatalf("got %q, want %q", frame, val)
		}
	}

	// 5. ReadFrame: esperas el error io.EOF
	if _, err := protocol.ReadFrame(&b); err != nil {
		if !errors.Is(err, io.EOF) {
			t.Fatalf("unexpected error, got: %q, want: %q", err.Error(), io.EOF)
		}
	}
}
