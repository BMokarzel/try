package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

// Commands are the input contracts of the application layer. Outer layers
// (HTTP handlers, CLI, message consumers) build these from raw input and hand
// them to the use cases. Keeping commands here — not in the domain — means
// the domain never knows that a "request" exists.

type InitEnrollmentCommand struct {
	ID       string
	FlowType dom.FlowType
}

type SubmitStepCommand struct {
	EnrollmentID string
	StepKey      dom.StepKey
	Payload      dom.StepPayload
}

type GetPreviewCommand struct {
	EnrollmentID string
	StepKey      dom.StepKey
}

type FinishEnrollmentCommand struct {
	EnrollmentID string
}

type GetStatusCommand struct {
	EnrollmentID string
}
