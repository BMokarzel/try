package enrollment

// EnrollmentRepository persists the Enrollment aggregate. Implemented by infra.
type EnrollmentRepository interface {
	Get(id string) (*Enrollment, error)
	Save(e *Enrollment) error
}

// FlowRepository resolves which Flow applies to a given enrollment. Letting
// this be a port (instead of a static map) means the Flow can later depend on
// segmentation, A/B, eligibility, etc., without changing the use cases.
type FlowRepository interface {
	ForEnrollment(id string) (*Flow, error)
}

// StepStateRepository persists step-level state (the data each step submits).
// Keying by (enrollmentID, StepKey) keeps step payloads opaque to storage.
type StepStateRepository interface {
	Get(enrollmentID string, key StepKey) (any, error)
	Save(enrollmentID string, key StepKey, state any) error
}

// EligibilityProvider answers whether an enrollment may proceed. Separate
// port because eligibility is typically read-only and may be external.
type EligibilityProvider interface {
	Check(enrollmentID string) (Eligibility, error)
}

type Eligibility struct {
	Eligible bool
	Reasons  []string
}
