package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

// SubmitStepUseCase orchestrates a step submission. It depends only on
// domain ports — concrete repositories are injected at composition root.
type SubmitStepUseCase struct {
	Enrollments dom.EnrollmentRepository
	Flows       dom.FlowRepository
	States      dom.StepStateRepository
}

func (u *SubmitStepUseCase) Execute(cmd SubmitStepCommand) error {
	enr, err := u.Enrollments.Get(cmd.EnrollmentID)
	if err != nil {
		return err
	}
	if enr.Status != dom.StatusActive {
		return dom.ErrInvalidStatus
	}

	flow, err := u.Flows.ForEnrollment(cmd.EnrollmentID)
	if err != nil {
		return err
	}

	step, err := flow.Step(cmd.StepKey)
	if err != nil {
		return err
	}

	if err := step.Validate(cmd.Payload); err != nil {
		return err
	}

	result, err := step.Submit(cmd.Payload)
	if err != nil {
		return err
	}

	return u.States.Save(cmd.EnrollmentID, cmd.StepKey, result.Data)
}
