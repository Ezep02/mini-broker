package protocol

import (
	"encoding/binary"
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

func ReadFrame(w io.Reader) ([]byte, error) {

	return nil, nil
}
