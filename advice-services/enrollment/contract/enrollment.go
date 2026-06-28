package contract

import "context"

// Enrollment is the aggregate root. It does not resolve the flow directly;
// it defines the flows and orchestrates the process.
type Enrollment interface {
	GetStatus(ctx context.Context) (EnrollmentStatus, error)
	SubmitStep(ctx context.Context, stepName string, payload any) error
}

// EnrollmentStatus is the kernel's view of where an enrollment stands.
// Concrete fields are intentionally minimal here; richer status payloads
// can be carried by product-specific extensions.
type EnrollmentStatus struct{}
