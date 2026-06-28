package steps

import (
	"context"
	"fmt"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
	"github.com/BMokarzel/try/advice-services/enrollment/contract"
)

// KeyFinancialProfile is the canonical step key for the financial profile.
// Declared here (next to the step itself) so flow assembly references a
// single source of truth.
const KeyFinancialProfile contract.StepKey = "financial_profile"

// FinancialProfileDetail is the typed payload Submit accepts. Concrete steps
// expose their payload types so consumers can build inputs without
// reflection; the contract.Step interface only sees `any` to keep the
// kernel agnostic.
type FinancialProfileDetail struct {
	Name                 string
	LastName             string
	Birthday             string
	RetirementAge        string
	TaxRegion            string
	PartnerOption        bool
	PartnerName          string
	PartnerLastName      string
	PartnerBirthday      string
	PartnerRetirementAge string
}

// FinancialProfile collects investor (and optional partner) profile data.
// It persists to two backends (AVE for the primary record, PM5 when a
// partner is declared) via StepStateRepository ports.
type FinancialProfile struct {
	stepKey contract.StepKey
	ave     contract.StepStateRepository
	pm5     contract.StepStateRepository
	logger  contract.Logger
	tracer  contract.Tracer
}

// Compile-time check that *FinancialProfile satisfies contract.Step.
var _ contract.Step = (*FinancialProfile)(nil)

func NewFinancialProfile(
	key contract.StepKey,
	ave, pm5 contract.StepStateRepository,
	logger contract.Logger,
	tracer contract.Tracer,
) *FinancialProfile {
	return &FinancialProfile{
		stepKey: key,
		ave:     ave,
		pm5:     pm5,
		logger:  logger,
		tracer:  tracer,
	}
}

func (fp *FinancialProfile) Key() contract.StepKey {
	return fp.stepKey
}

func (fp *FinancialProfile) Validate(payload any) error {
	data, ok := payload.(FinancialProfileDetail)
	if !ok {
		return fmt.Errorf("%w: expected FinancialProfileDetail, got %T", commun_errors.ErrInvalidPayload, payload)
	}
	if data.Name == "" {
		return fmt.Errorf("%w: name is required", commun_errors.ErrInvalidPayload)
	}
	if data.Birthday == "" {
		return fmt.Errorf("%w: birthday is required", commun_errors.ErrInvalidPayload)
	}
	return nil
}

func (fp *FinancialProfile) Submit(ctx context.Context, payload any) error {
	data, ok := payload.(FinancialProfileDetail)
	if !ok {
		return fmt.Errorf("%w: expected FinancialProfileDetail, got %T", commun_errors.ErrInvalidPayload, payload)
	}
	if err := fp.Validate(data); err != nil {
		return err
	}
	if err := fp.ave.Save(ctx, fp.stepKey, data); err != nil {
		if fp.logger != nil {
			fp.logger.Error(ctx, "financial_profile: save to AVE failed", err)
		}
		return fmt.Errorf("save financial profile to AVE: %w", err)
	}
	if data.PartnerOption {
		if err := fp.pm5.Save(ctx, fp.stepKey, data); err != nil {
			if fp.logger != nil {
				fp.logger.Error(ctx, "financial_profile: save to PM5 failed", err)
			}
			return fmt.Errorf("save financial profile to PM5: %w", err)
		}
	}
	return nil
}

func (fp *FinancialProfile) Preview(ctx context.Context) (contract.StepPreview, error) {
	data, err := fp.ave.Get(ctx, fp.stepKey)
	if err != nil {
		if fp.logger != nil {
			fp.logger.Error(ctx, "financial_profile: load from AVE failed", err)
		}
		return contract.StepPreview{}, fmt.Errorf("load financial profile from AVE: %w", err)
	}
	res, ok := data.(FinancialProfileDetail)
	if !ok {
		return contract.StepPreview{}, fmt.Errorf("%w: expected FinancialProfileDetail in AVE, got %T", commun_errors.ErrInvalidPayload, data)
	}
	return contract.StepPreview{Data: res}, nil
}

// Describe implements contract.Describable so the lib-doc generator can
// surface this step's payload shape without runtime type assertions.
func (fp *FinancialProfile) Describe() contract.StepDescriptor {
	return contract.StepDescriptor{
		Key:         fp.stepKey,
		Title:       "Financial Profile",
		Description: "Collects the investor's profile data (and optionally a partner's) used downstream by the advice engine.",
		Input:       FinancialProfileDetail{},
		Output:      FinancialProfileDetail{},
	}
}
