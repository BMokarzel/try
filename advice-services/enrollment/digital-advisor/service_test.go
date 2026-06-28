package digitaladvisor_test

import (
	"context"
	"errors"
	"testing"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
	"github.com/BMokarzel/try/advice-services/enrollment/contract"
	digitaladvisor "github.com/BMokarzel/try/advice-services/enrollment/digital-advisor"
	"github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi"
	"github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi/steps"
)

// --- Fakes ----------------------------------------------------------------

// fakeOrchestrator pretends a single enrollment is in flight. It remembers
// only the FlowType set by Init, which is what GetFlow returns. The library
// no longer carries enrollment identifiers across calls, so neither does
// this fake.
type fakeOrchestrator struct {
	flow contract.FlowType
	set  bool
}

func (f *fakeOrchestrator) Init(_ context.Context, flowType contract.FlowType) error {
	f.flow = flowType
	f.set = true
	return nil
}

func (f *fakeOrchestrator) Finish(_ context.Context) error {
	if !f.set {
		return errors.New("no enrollment in flight")
	}
	return nil
}

func (f *fakeOrchestrator) GetStatus(_ context.Context) (*contract.EnrollmentStatus, error) {
	if !f.set {
		return nil, errors.New("no enrollment in flight")
	}
	return &contract.EnrollmentStatus{}, nil
}

func (f *fakeOrchestrator) GetFlow(_ context.Context) (contract.FlowType, error) {
	if !f.set {
		return "", commun_errors.ErrUnknownFlowType
	}
	return f.flow, nil
}

// fakeStepStateRepo is an in-memory store keyed only by StepKey.
type fakeStepStateRepo struct {
	data map[contract.StepKey]any
}

func newFakeStepStateRepo() *fakeStepStateRepo {
	return &fakeStepStateRepo{data: map[contract.StepKey]any{}}
}

func (f *fakeStepStateRepo) Get(_ context.Context, stepKey contract.StepKey) (any, error) {
	return f.data[stepKey], nil
}

func (f *fakeStepStateRepo) Save(_ context.Context, stepKey contract.StepKey, payload any) error {
	f.data[stepKey] = payload
	return nil
}

type fakeEligibility struct{}

func (fakeEligibility) Check(context.Context) (contract.EligibilityEvaluation, error) {
	return contract.EligibilityEvaluation{Eligible: true}, nil
}

// --- Helpers --------------------------------------------------------------

func newService() *digitaladvisor.Service {
	return digitaladvisor.New(
		nil, // logger (optional)
		nil, // tracer (optional)
		newFakeStepStateRepo(),
		newFakeStepStateRepo(),
		fakeEligibility{},
		&fakeOrchestrator{},
	)
}

// --- Tests ----------------------------------------------------------------

func TestService_Init_HappyPath(t *testing.T) {
	svc := newService()
	if err := svc.Init(context.Background(), contract.InitInput{FlowType: pi.FlowType}); err != nil {
		t.Fatalf("Init returned unexpected error: %v", err)
	}
}

func TestService_Init_UnknownFlowType(t *testing.T) {
	svc := newService()
	err := svc.Init(context.Background(), contract.InitInput{FlowType: contract.FlowType("ghost-product")})
	if err == nil {
		t.Fatalf("expected error for unknown FlowType, got nil")
	}
	if !errors.Is(err, commun_errors.ErrUnknownFlowType) {
		t.Fatalf("expected ErrUnknownFlowType, got %v", err)
	}
}

func TestService_SubmitStep_HappyPath(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	if err := svc.Init(ctx, contract.InitInput{FlowType: pi.FlowType}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	err := svc.SubmitStep(ctx, contract.SubmitStepInput{
		StepKey: steps.KeyFinancialProfile,
		Payload: steps.FinancialProfileDetail{
			Name:     "Alice",
			LastName: "Doe",
			Birthday: "1990-04-12",
		},
	})
	if err != nil {
		t.Fatalf("SubmitStep returned unexpected error: %v", err)
	}
}

func TestService_SubmitStep_InvalidPayload(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	if err := svc.Init(ctx, contract.InitInput{FlowType: pi.FlowType}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	err := svc.SubmitStep(ctx, contract.SubmitStepInput{
		StepKey: steps.KeyFinancialProfile,
		Payload: "not a FinancialProfileDetail",
	})
	if err == nil {
		t.Fatalf("expected error for invalid payload, got nil")
	}
	if !errors.Is(err, commun_errors.ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload, got %v", err)
	}
}

func TestService_SubmitStep_MissingRequiredField(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	_ = svc.Init(ctx, contract.InitInput{FlowType: pi.FlowType})

	err := svc.SubmitStep(ctx, contract.SubmitStepInput{
		StepKey: steps.KeyFinancialProfile,
		Payload: steps.FinancialProfileDetail{
			Name:     "",
			Birthday: "1990-04-12",
		},
	})
	if err == nil {
		t.Fatalf("expected error for missing Name, got nil")
	}
	if !errors.Is(err, commun_errors.ErrInvalidPayload) {
		t.Fatalf("expected ErrInvalidPayload, got %v", err)
	}
}

func TestService_GetStatus_HappyPath(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	if err := svc.Init(ctx, contract.InitInput{FlowType: pi.FlowType}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	if _, err := svc.GetStatus(ctx); err != nil {
		t.Fatalf("GetStatus returned unexpected error: %v", err)
	}
}

func TestService_SatisfiesContract(t *testing.T) {
	// Verifies at runtime what the compile-time check in service.go already
	// asserts: *Service implements contract.Service. Keeps the assertion
	// alive in test output if someone ever drops the var _ check.
	var _ contract.Service = newService()
}
