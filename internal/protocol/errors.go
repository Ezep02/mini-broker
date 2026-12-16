package protocol

import "errors"

var (
	ErrFrameTooLarge  = errors.New("frame too large")
	ErrInvalidJSON    = errors.New("invalid json")
	ErrUnknownType    = errors.New("unknown type")
	ErrMissingTopic   = errors.New("missing topic")
	ErrMissingPayload = errors.New("missing payload")
)
