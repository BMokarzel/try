package financial_profile

import (
	"errors"

	"github.com/BMokarzel/try/digital-advisor/enrollment"
)

const Key enrollment.StepKey = "financial_profile"

type PartnerDetail struct {
	PartnerName     string
	PartnerLastName string
	Birthday        string
	RetirementAge   string
}

type FinancialProfileDetail struct {
	Name          string
	LastName      string
	Birthday      string
	RetirementAge string
	TaxRegion     string
	PartnerDetail PartnerDetail
}

// Step is a pure domain rule for the financial profile step. It carries no
// repository — persistence lives at the use case level. This makes the rule
// trivially unit-testable and free of infra concerns.
type Step struct{}

func New() *Step { return &Step{} }

func (Step) Key() enrollment.StepKey { return Key }

func (Step) Validate(p enrollment.StepPayload) error {
	d, ok := p.(FinancialProfileDetail)
	if !ok {
		return enrollment.ErrInvalidPayload
	}
	if d.Name == "" {
		return errors.New("name is required")
	}
	if d.Birthday == "" {
		return errors.New("birthday is required")
	}
	return nil
}

func (s Step) Submit(p enrollment.StepPayload) (enrollment.StepResult, error) {
	if err := s.Validate(p); err != nil {
		return enrollment.StepResult{}, err
	}
	return enrollment.StepResult{Data: p.(FinancialProfileDetail)}, nil
}

func (Step) Preview(state any) (enrollment.StepPreview, error) {
	if state == nil {
		return enrollment.StepPreview{}, nil
	}
	d, ok := state.(FinancialProfileDetail)
	if !ok {
		return enrollment.StepPreview{}, enrollment.ErrInvalidPayload
	}
	return enrollment.StepPreview{Data: d}, nil
}
