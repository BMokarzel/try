package enrollment

import (
	"errors"
	"strings"
)

// StepKey identifies a step within a flow. Domain-level type so outer layers
// (HTTP, CLI) translate strings into a domain identity at the boundary.
type StepKey string

// StepPayload is the input handed to a step. It's `any` because each step
// accepts a different shape; concrete steps type-assert internally.
type StepPayload any

var (
	ErrInvalidStepKey = errors.New("invalid step key")
	ErrInvalidPayload = errors.New("invalid step payload")
	ErrStepNotFound   = errors.New("step not found")
)

// ParseStepKey validates the surface format of a step key. Whether the key
// actually exists is decided by the Flow it's looked up in.
func ParseStepKey(s string) (StepKey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ErrInvalidStepKey
	}
	return StepKey(s), nil
}

// StepResult is what the step produces from a successful submit. The use case
// decides how to persist it.
type StepResult struct {
	Data any
}

// StepPreview is what the step renders for a "show me what's saved" query.
type StepPreview struct {
	Data any
}

// Step is the contract every enrollment step must satisfy. It carries no
// infrastructure (no repository); it's a pure transform from payload/state to
// validation result, submit result, or preview.
type Step interface {
	Key() StepKey
	Validate(StepPayload) error
	Submit(StepPayload) (StepResult, error)
	Preview(state any) (StepPreview, error)
}
