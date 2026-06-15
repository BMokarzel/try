package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

type GetPreviewUseCase struct {
	Flows  dom.FlowRepository
	States dom.StepStateRepository
}

func (u *GetPreviewUseCase) Execute(cmd GetPreviewCommand) (dom.StepPreview, error) {
	flow, err := u.Flows.ForEnrollment(cmd.EnrollmentID)
	if err != nil {
		return dom.StepPreview{}, err
	}

	step, err := flow.Step(cmd.StepKey)
	if err != nil {
		return dom.StepPreview{}, err
	}

	state, err := u.States.Get(cmd.EnrollmentID, cmd.StepKey)
	if err != nil {
		return dom.StepPreview{}, err
	}

	return step.Preview(state)
}
