package contract

import "context"

// EligibilityProvider answers whether the current enrollment may proceed.
// The kernel owns the response shape (EligibilityEvaluation) so consumers
// don't leak vendor/legacy types (ES2, etc.) into the contract — the
// adapter that talks to ES2 translates at its boundary.
type EligibilityProvider interface {
	Check(ctx context.Context) (EligibilityEvaluation, error)
}

// EligibilityEvaluation is the kernel's own vocabulary for "can this
// enrollment proceed?". Adapters map external responses into this shape.
type EligibilityEvaluation struct {
	Eligible            bool
	IneligibilityReason IneligibilityReason
}

// IneligibilityReason is a typed string the kernel exposes so consumers can
// switch on causes without parsing free-form text. New reasons are added
// here as the domain learns them.
type IneligibilityReason string

const (
	IneligibilityMinimumAccountValue IneligibilityReason = "minimum_account_value"
)
