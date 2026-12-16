package protocol_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/Ezep02/mini-broker/internal/protocol"
)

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

func TestReadMessage_TwoMessagesThenEOF(t *testing.T) {
	pub := protocol.BrokerMessage{
		Type:    protocol.Pub,
		Topic:   "order",
		Payload: json.RawMessage(`{"id":1}`),
	}
	ok := protocol.BrokerMessage{Type: protocol.Ok}

	var b bytes.Buffer

	for _, m := range []protocol.BrokerMessage{pub, ok} {
		if err := protocol.WriteMessage(&b, m); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}

	got, err := protocol.ReadMessage(&b)
	if err != nil {
		t.Fatalf("ReadMessage (PUB): %v", err)
	}
	if got.Type != pub.Type || got.Topic != pub.Topic || string(got.Payload) != string(pub.Payload) {
		t.Fatalf("PUB: got type=%s topic=%s payload=%s, want type=%s topic=%s payload=%s",
			got.Type, got.Topic, got.Payload, pub.Type, pub.Topic, pub.Payload)
	}

	got, err = protocol.ReadMessage(&b)
	if err != nil {
		t.Fatalf("ReadMessage (OK): %v", err)
	}
	if got.Type != ok.Type || got.Topic != "" || len(got.Payload) != 0 {
		t.Fatalf("OK: got type=%s topic=%q payload=%s, want solo type=%s", got.Type, got.Topic, got.Payload, ok.Type)
	}

	if _, err = protocol.ReadMessage(&b); !errors.Is(err, io.EOF) {
		t.Fatalf("tercera lectura: got %v, want %v", err, io.EOF)
	}
}
