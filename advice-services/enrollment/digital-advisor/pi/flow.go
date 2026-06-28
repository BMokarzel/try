package pi

import (
	"context"
	"fmt"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
	"github.com/BMokarzel/try/advice-services/enrollment/contract"
	"github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi/steps"
)

// FlowType is this pack's identifier. The kernel keeps FlowType as a plain
// string — each pack declares its own const so the kernel stays agnostic of
// which products exist.
const FlowType contract.FlowType = "pi"

// Flow is the PI enrollment flow's orchestrator: it owns the step registry
// and delegates lifecycle calls to the orchestrator repository.
type Flow struct {
	steps        map[contract.StepKey]contract.Step
	eligibility  contract.EligibilityProvider
	orchestrator contract.OrchestratorRepository
	logger       contract.Logger
	tracer       contract.Tracer
}

// Compile-time check that *Flow satisfies the kernel contract.
var _ contract.EnrollmentFlow = (*Flow)(nil)

// NewFlow assembles the PI enrollment flow. Adding a new step = constructing
// it here and inserting into the steps map.
func NewFlow(
	logger contract.Logger,
	tracer contract.Tracer,
	ave, pm5 contract.StepStateRepository,
	es2 contract.EligibilityProvider,
	vrz contract.OrchestratorRepository,
) *Flow {
	stepMap := make(map[contract.StepKey]contract.Step)
	stepMap[steps.KeyFinancialProfile] = steps.NewFinancialProfile(
		steps.KeyFinancialProfile, ave, pm5, logger, tracer,
	)

	return &Flow{
		steps:        stepMap,
		eligibility:  es2,
		orchestrator: vrz,
		logger:       logger,
		tracer:       tracer,
	}
}

// Init is the flow-specific hook called by the service after the
// orchestrator has registered a new enrollment. PI has nothing
// flow-specific to do here today; this is the seam where eligibility
// re-checks or pack-local bookkeeping would land.
func (f *Flow) Init(ctx context.Context) error {
	return nil
}

func (f *Flow) Finish(ctx context.Context) error {
	if err := f.orchestrator.Finish(ctx); err != nil {
		return fmt.Errorf("pi: finish enrollment: %w", err)
	}
	return nil
}

func (f *Flow) GetStatus(ctx context.Context) (*contract.EnrollmentStatus, error) {
	status, err := f.orchestrator.GetStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("pi: get status: %w", err)
	}
	return status, nil
}

func (f *Flow) SubmitStep(ctx context.Context, stepKey contract.StepKey, payload any) error {
	step, ok := f.steps[stepKey]
	if !ok {
		return fmt.Errorf("pi: %w: %q", commun_errors.ErrStepNotFound, stepKey)
	}
	if err := step.Submit(ctx, payload); err != nil {
		return fmt.Errorf("pi: submit step %q: %w", stepKey, err)
	}
	return nil
}

func (f *Flow) GetPreview(ctx context.Context, stepKey contract.StepKey) (contract.StepPreview, error) {
	step, ok := f.steps[stepKey]
	if !ok {
		return contract.StepPreview{}, fmt.Errorf("pi: %w: %q", commun_errors.ErrStepNotFound, stepKey)
	}
	preview, err := step.Preview(ctx)
	if err != nil {
		return contract.StepPreview{}, fmt.Errorf("pi: preview step %q: %w", stepKey, err)
	}
	return preview, nil
}

// Describe implements contract.DescribableFlow. It walks the flow's own
// steps map, collects every step that satisfies contract.Describable, and
// returns the aggregate descriptor. Steps that don't implement Describable
// are silently skipped — by design, since this is the lib-doc contract.
func (f *Flow) Describe() contract.FlowDescriptor {
	desc := contract.FlowDescriptor{
		Type:        FlowType,
		Title:       "Personal Investor",
		Description: "Enrollment flow for retail (PI) accounts.",
	}
	for _, step := range f.steps {
		if dd, ok := step.(contract.Describable); ok {
			desc.Steps = append(desc.Steps, dd.Describe())
		}
	}
	return desc
}
