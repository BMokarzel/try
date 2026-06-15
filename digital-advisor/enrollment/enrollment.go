package enrollment

import "errors"

type Status string

const (
	StatusPending  Status = "pending"
	StatusActive   Status = "active"
	StatusFinished Status = "finished"
)

var ErrInvalidStatus = errors.New("invalid enrollment status transition")

// Enrollment is the aggregate root: identity + lifecycle status + which flow.
// It does not hold the Flow itself — the use case resolves the flow via the
// FlowRepository so persistence and composition stay decoupled.
type Enrollment struct {
	ID       string
	FlowType FlowType
	Status   Status
}

func NewEnrollment(id string, ft FlowType) *Enrollment {
	return &Enrollment{ID: id, FlowType: ft, Status: StatusPending}
}

func (e *Enrollment) Start() error {
	if e.Status != StatusPending {
		return ErrInvalidStatus
	}
	e.Status = StatusActive
	return nil
}

func (e *Enrollment) Finish() error {
	if e.Status != StatusActive {
		return ErrInvalidStatus
	}
	e.Status = StatusFinished
	return nil
}
