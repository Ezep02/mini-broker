package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func MessageDecoder(payload []byte) (*BrokerMessage, error) {

	var data BrokerMessage

	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}

	switch data.Type {
	case Pub, Sub, Msg, Ok, Err:
	default:
		return nil, ErrUnknownType
	}

	switch data.Type {

	case Pub:
		if data.Topic == "" {
			return nil, ErrMissingTopic
		}

		if len(data.Payload) == 0 || bytes.Equal(data.Payload, []byte("null")) {
			return nil, ErrMissingPayload
		}

	case Sub:
		if data.Topic == "" {
			return nil, ErrMissingTopic
		}
	}

	return &data, nil
}

func MessageEncoder(message BrokerMessage) ([]byte, error) {

	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func WriteMessage(w io.Writer, m BrokerMessage) error {

	encoded, err := MessageEncoder(m)
	if err != nil {
		return err
	}

	return WriteFrame(w, encoded)
}

func ReadMessage(r io.Reader) (*BrokerMessage, error) {

	frame, err := ReadFrame(r)
	if err != nil {
		return nil, err
	}

	return MessageDecoder(frame)
}
