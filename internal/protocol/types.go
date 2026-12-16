package protocol

import "encoding/json"

type MessageType string

const (
	Pub MessageType = "PUB"
	Sub MessageType = "SUB"
	Msg MessageType = "MSG"
	Ok  MessageType = "OK"
	Err MessageType = "ERR"
)

type BrokerMessage struct {
	Type    MessageType     `json:"type"`
	Topic   string          `json:"topic,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
	Error   string          `json:"error,omitempty"`
}
