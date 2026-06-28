package contract

import (
	"context"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
)

// FlowType identifies a concrete enrollment flow (e.g. "pi", "vws"). The
// kernel intentionally does NOT enumerate known flow types — each domain pack
// declares its own const. Parsing a string into a FlowType is the BFF's job,
// since only the BFF knows which packs it imported.
type FlowType string

// EnrollmentFlow is the orchestration unit a product pack exposes. The
// service (facade) holds one EnrollmentFlow per registered FlowType and
// delegates use-case calls to it once a flow has been resolved for the
// current enrollment.
type EnrollmentFlow interface {
	Init(ctx context.Context) error
	Finish(ctx context.Context) error
	GetStatus(ctx context.Context) (*EnrollmentStatus, error)
	SubmitStep(ctx context.Context, stepKey StepKey, payload any) error
	GetPreview(ctx context.Context, stepKey StepKey) (StepPreview, error)
}

// Flow is a collection of Steps keyed by StepKey, with O(1) lookup. It owns
// no state — it's the "what steps exist and how to address them" object.
// Packs may either use *Flow directly or maintain their own map; the kernel
// does not require either.
type Flow struct {
	Type  FlowType
	steps map[StepKey]Step
}

func (f *Flow) Step(k StepKey) (Step, error) {
	s, ok := f.steps[k]
	if !ok {
		return nil, commun_errors.ErrStepNotFound
	}
	return s, nil
}

func (f *Flow) Keys() []StepKey {
	keys := make([]StepKey, 0, len(f.steps))
	for k := range f.steps {
		keys = append(keys, k)
	}
	return keys
}
