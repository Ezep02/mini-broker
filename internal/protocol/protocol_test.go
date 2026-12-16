package protocol_test

import (
	"bytes"
	"encoding/json"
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

func TestMessageDecoder(t *testing.T) {

	cases := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"PUB con objeto", `{"type":"PUB","topic":"order","payload":{"id":1}}`, nil},
		{"PUB con string", `{"type":"PUB","topic":"order","payload":"hola"}`, nil},
		{"SUB válido", `{"type":"SUB","topic":"order"}`, nil},
		{"OK válido", `{"type":"OK"}`, nil},
		{"ERR con motivo", `{"type":"ERR","error":"error cargado"}`, nil},
		{"JSON roto", `{"type":`, protocol.ErrInvalidJSON},
		{"JSON de otra forma", `[1,2,3]`, protocol.ErrInvalidJSON},
		{"type desconocido", `{"type":"HOLA"}`, protocol.ErrUnknownType},
		{"sin type", `{}`, protocol.ErrUnknownType},
		{"PUB sin topic", `{"type":"PUB","payload":"x"}`, protocol.ErrMissingTopic},
		{"SUB sin topic", `{"type":"SUB"}`, protocol.ErrMissingTopic},
		{"PUB sin payload", `{"type":"PUB","topic":"order"}`, protocol.ErrMissingPayload},
		{"PUB con null", `{"type":"PUB","topic":"order","payload":null}`, protocol.ErrMissingPayload},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := protocol.MessageDecoder([]byte(c.input))

			if !errors.Is(err, c.wantErr) {
				t.Fatalf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestMessageEncoder(t *testing.T) {

	cases := []struct {
		name    string
		input   protocol.BrokerMessage
		want    string
		wantErr bool
	}{
		{
			name:  "OK",
			input: protocol.BrokerMessage{Type: protocol.Ok},
			want:  `{"type":"OK"}`,
		},
		{
			name:  "SUB",
			input: protocol.BrokerMessage{Type: protocol.Sub, Topic: "order"},
			want:  `{"type":"SUB","topic":"order"}`,
		},
		{
			name:  "PUB con objeto",
			input: protocol.BrokerMessage{Type: protocol.Pub, Topic: "order", Payload: json.RawMessage(`{"id":1}`)},
			want:  `{"type":"PUB","topic":"order","payload":{"id":1}}`,
		},
		{
			name:  "ERR con motivo",
			input: protocol.BrokerMessage{Type: protocol.Err, Error: "error cargado"},
			want:  `{"type":"ERR","error":"error cargado"}`,
		},
		{
			name:    "PUB con payload inválido",
			input:   protocol.BrokerMessage{Type: protocol.Pub, Topic: "order", Payload: json.RawMessage(`hola`)},
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := protocol.MessageEncoder(c.input)

			if (err != nil) != c.wantErr {
				t.Fatalf("got err=%v, wantErr=%v", err, c.wantErr)
			}

			if c.wantErr {
				return
			}

			if string(got) != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}
