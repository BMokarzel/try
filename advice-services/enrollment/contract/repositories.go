package contract

import "context"

// OrchestratorRepository drives the enrollment lifecycle in whichever
// upstream system owns "an enrollment exists / is in progress / is done"
// (Vortex, a relational table, etc.). It also reports which FlowType the
// current enrollment is running so the service can route subsequent calls
// (SubmitStep, GetStatus, …) to the correct flow.
//
// All methods are scoped to "the current enrollment" — the adapter that
// implements this port knows which enrollment that is (e.g. via the
// request-scoped context or a closure built at construction time).
type OrchestratorRepository interface {
	Init(ctx context.Context, flowType FlowType) error
	Finish(ctx context.Context) error
	GetStatus(ctx context.Context) (*EnrollmentStatus, error)
	// GetFlow returns the FlowType associated with the current enrollment
	// so the service can resolve which flow pack to delegate to. Returns
	// ErrUnknownFlowType (or a wrapped variant) when no flow is set.
	GetFlow(ctx context.Context) (FlowType, error)
}

// StepStateRepository persists step-level state (the data each step submits).
// Keying by StepKey alone keeps step payloads opaque to storage; the
// "which enrollment owns this state" dimension lives inside the adapter.
type StepStateRepository interface {
	Get(ctx context.Context, stepKey StepKey) (any, error)
	Save(ctx context.Context, stepKey StepKey, payload any) error
}
