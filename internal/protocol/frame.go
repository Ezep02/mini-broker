package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

const maxFrameSize = 1 << 20

func WriteFrame(w io.Writer, payload []byte) error {

	header := make([]byte, 4)

	if len(payload) > maxFrameSize {
		return ErrFrameTooLarge
	}

	binary.BigEndian.PutUint32(header, uint32(len(payload)))

	if _, err := w.Write(header); err != nil {
		return err
	}

	if _, err := w.Write(payload); err != nil {
		return err
	}

	return nil
}

func ReadFrame(r io.Reader) ([]byte, error) {
	header := make([]byte, 4)

	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}

	payloadSize := binary.BigEndian.Uint32(header)

	if payloadSize > maxFrameSize {
		return nil, ErrFrameTooLarge
	}

	payload := make([]byte, payloadSize)

	if _, err := io.ReadFull(r, payload); err != nil {

		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}

		return nil, err
	}

	return payload, nil
}
