package enrollment

import dom "github.com/BMokarzel/try/digital-advisor/enrollment"

type FinishEnrollmentUseCase struct {
	Enrollments dom.EnrollmentRepository
}

func (u *FinishEnrollmentUseCase) Execute(cmd FinishEnrollmentCommand) error {
	enr, err := u.Enrollments.Get(cmd.EnrollmentID)
	if err != nil {
		return err
	}
	if err := enr.Finish(); err != nil {
		return err
	}
	return u.Enrollments.Save(enr)
}
