package contract

import "context"

// Service is the public surface every enrollment product (e.g. DigitalAdvisor,
// PersonalAdvisor) exposes to its controller layer. It's the application-level
// facade: each method is a use case.
//
// The library is intentionally agnostic to enrollment and user identifiers.
// Whoever wires the ports (BFF/controller) is expected to scope those
// identifiers into the concrete adapters — typically via context, a
// per-request repository, or a closure. The kernel never sees the IDs.
type Service interface {
	Init(ctx context.Context, in InitInput) error
	SubmitStep(ctx context.Context, in SubmitStepInput) error
	GetStatus(ctx context.Context) (EnrollmentStatus, error)
	Finish(ctx context.Context) error
	GetPreview(ctx context.Context, in GetPreviewInput) (StepPreview, error)
}

// InitInput starts a new enrollment under an explicit flow. The FlowType is
// chosen by the caller (BFF/controller); the service does not infer it.
type InitInput struct {
	FlowType FlowType
}

// SubmitStepInput pushes a step payload into the current enrollment. Payload
// is opaque (`any`) because each step accepts a different shape; the
// concrete step type-asserts internally and returns ErrInvalidPayload on
// mismatch.
type SubmitStepInput struct {
	StepKey StepKey
	Payload any
}

// GetPreviewInput asks a step to render what is currently saved (a
// "show me what I submitted" query). Useful for resume flows and review
// screens.
type GetPreviewInput struct {
	StepKey StepKey
}
