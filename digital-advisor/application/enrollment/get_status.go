package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

type GetStatusUseCase struct {
	Enrollments dom.EnrollmentRepository
}

func (u *GetStatusUseCase) Execute(cmd GetStatusCommand) (dom.Status, error) {
	enr, err := u.Enrollments.Get(cmd.EnrollmentID)
	if err != nil {
		return "", err
	}
	return enr.Status, nil
}
