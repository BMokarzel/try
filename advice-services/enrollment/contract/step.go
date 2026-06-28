package contract

import (
	"context"
	"strings"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
)

// StepKey identifies a step within a flow. Domain-level type so outer layers
// (HTTP, CLI) translate strings into a domain identity at the boundary.
type StepKey string

// ParseStepKey validates the surface format of a step key. Whether the key
// actually exists is decided by the Flow it's looked up in.
func ParseStepKey(s string) (StepKey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", commun_errors.ErrInvalidStepKey
	}
	return StepKey(s), nil
}

// StepResult is what a step produces from a successful submit. Reserved for
// future use — currently the service treats Submit as a void/error operation.
type StepResult struct {
	Data any
}

// StepPreview is what a step renders for a "show me what's saved" query.
// Data is opaque so the concrete payload type can vary per step.
type StepPreview struct {
	Data any
}

// Step is the contract every enrollment step must satisfy. It carries no
// infrastructure ownership directly — concrete steps receive repositories
// via their constructor. The interface is a pure transform from payload/
// state to validation result, submit result, or preview.
type Step interface {
	Key() StepKey
	Validate(payload any) error
	Submit(ctx context.Context, payload any) error
	Preview(ctx context.Context) (StepPreview, error)
}
