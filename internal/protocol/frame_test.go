package protocol_test

import (
	"bytes"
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
