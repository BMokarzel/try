package commun_errors

import "errors"

// Sentinels exposed by the enrollment kernel. Consumers map these to
// transport-level errors (HTTP status, gRPC code, etc.) at the BFF boundary
// using errors.Is.
var (
	ErrInvalidStatus   = errors.New("invalid enrollment status transition")
	ErrInvalidStepKey  = errors.New("invalid step key")
	ErrInvalidPayload  = errors.New("invalid step payload")
	ErrStepNotFound    = errors.New("step not found")
	ErrUnknownFlowType = errors.New("unknown flow type")
)
