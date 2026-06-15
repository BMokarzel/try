package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

type InitEnrollmentUseCase struct {
	Enrollments dom.EnrollmentRepository
	Eligibility dom.EligibilityProvider
}

func (u *InitEnrollmentUseCase) Execute(cmd InitEnrollmentCommand) (*dom.Enrollment, error) {
	enr := dom.NewEnrollment(cmd.ID, cmd.FlowType)

	if u.Eligibility != nil {
		elig, err := u.Eligibility.Check(enr.ID)
		if err != nil {
			return nil, err
		}
		if !elig.Eligible {
			return nil, dom.ErrInvalidStatus
		}
	}

	if err := enr.Start(); err != nil {
		return nil, err
	}
	if err := u.Enrollments.Save(enr); err != nil {
		return nil, err
	}
	return enr, nil
}
