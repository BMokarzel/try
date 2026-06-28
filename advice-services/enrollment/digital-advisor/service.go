// Package digitaladvisor is the Digital Advisor product's enrollment
// facade. It implements contract.Service by composing one or more flow
// packs (today only pi; vws/personal-advisor are future additions) over
// the kernel ports declared in contract/.
//
// The facade is agnostic to enrollment and user identifiers. Adapters
// passed to New() are expected to carry that scoping themselves (via
// context, closures, or per-request construction).
package digitaladvisor

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	commun_errors "github.com/BMokarzel/try/advice-services/enrollment/commun"
	"github.com/BMokarzel/try/advice-services/enrollment/contract"
	"github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi"
)

// Service is the Digital Advisor's enrollment facade. It owns a registry
// of flows keyed by FlowType and delegates use-case calls to the resolved
// flow.
type Service struct {
	flows        map[contract.FlowType]contract.EnrollmentFlow
	orchestrator contract.OrchestratorRepository
	logger       contract.Logger
	tracer       contract.Tracer
}

// Compile-time check that *Service satisfies the kernel facade contract.
var _ contract.Service = (*Service)(nil)

// New constructs the Digital Advisor service and registers its flow packs.
// Today only PI is registered; VWS will be added when its pack exists.
//
// All observability ports (logger, tracer) are optional — pass nil and the
// service treats them as no-ops. Repository ports are required.
func New(
	logger contract.Logger,
	tracer contract.Tracer,
	ave, pm5 contract.StepStateRepository,
	es2 contract.EligibilityProvider,
	vrz contract.OrchestratorRepository,
) *Service {
	flows := map[contract.FlowType]contract.EnrollmentFlow{
		pi.FlowType: pi.NewFlow(logger, tracer, ave, pm5, es2, vrz),
	}
	return &Service{
		flows:        flows,
		orchestrator: vrz,
		logger:       logger,
		tracer:       tracer,
	}
}

// Init starts a new enrollment under the requested flow. The orchestrator
// records the lifecycle entry; the flow pack runs any product-specific
// Init hook afterwards.
func (s *Service) Init(ctx context.Context, in contract.InitInput) error {
	flow, ok := s.flows[in.FlowType]
	if !ok {
		return fmt.Errorf("digitaladvisor: %w: %q", commun_errors.ErrUnknownFlowType, in.FlowType)
	}
	if err := s.orchestrator.Init(ctx, in.FlowType); err != nil {
		return fmt.Errorf("digitaladvisor: init enrollment: %w", err)
	}
	if err := flow.Init(ctx); err != nil {
		return fmt.Errorf("digitaladvisor: flow init: %w", err)
	}
	return nil
}

// SubmitStep resolves the current enrollment's flow and forwards the payload.
func (s *Service) SubmitStep(ctx context.Context, in contract.SubmitStepInput) error {
	flow, err := s.resolveFlow(ctx)
	if err != nil {
		return err
	}
	if err := flow.SubmitStep(ctx, in.StepKey, in.Payload); err != nil {
		return fmt.Errorf("digitaladvisor: submit step %q: %w", in.StepKey, err)
	}
	return nil
}

// GetStatus returns the orchestrator-backed status for the current
// enrollment via its flow.
func (s *Service) GetStatus(ctx context.Context) (contract.EnrollmentStatus, error) {
	flow, err := s.resolveFlow(ctx)
	if err != nil {
		return contract.EnrollmentStatus{}, err
	}
	status, err := flow.GetStatus(ctx)
	if err != nil {
		return contract.EnrollmentStatus{}, fmt.Errorf("digitaladvisor: get status: %w", err)
	}
	if status == nil {
		return contract.EnrollmentStatus{}, nil
	}
	return *status, nil
}

// Finish closes the current enrollment via its flow.
func (s *Service) Finish(ctx context.Context) error {
	flow, err := s.resolveFlow(ctx)
	if err != nil {
		return err
	}
	if err := flow.Finish(ctx); err != nil {
		return fmt.Errorf("digitaladvisor: finish: %w", err)
	}
	return nil
}

// GetPreview asks the flow's step to render its currently saved state.
func (s *Service) GetPreview(ctx context.Context, in contract.GetPreviewInput) (contract.StepPreview, error) {
	flow, err := s.resolveFlow(ctx)
	if err != nil {
		return contract.StepPreview{}, err
	}
	preview, err := flow.GetPreview(ctx, in.StepKey)
	if err != nil {
		return contract.StepPreview{}, fmt.Errorf("digitaladvisor: preview step %q: %w", in.StepKey, err)
	}
	return preview, nil
}

// resolveFlow looks up the EnrollmentFlow for the current enrollment by
// asking the orchestrator which FlowType it belongs to.
func (s *Service) resolveFlow(ctx context.Context) (contract.EnrollmentFlow, error) {
	ft, err := s.orchestrator.GetFlow(ctx)
	if err != nil {
		return nil, fmt.Errorf("digitaladvisor: resolve flow: %w", err)
	}
	flow, ok := s.flows[ft]
	if !ok {
		return nil, fmt.Errorf("digitaladvisor: %w: %q", commun_errors.ErrUnknownFlowType, ft)
	}
	return flow, nil
}

// Describe walks every registered flow, asks each one to describe itself
// (those that implement contract.DescribableFlow), and aggregates the
// result into a single Catalog. The local FlowType key (the kernel's view
// of "which slot is this flow registered under") overrides the flow's own
// Type, so two distinct registrations of the same pack stay distinguishable
// in the catalog.
func (s *Service) Describe() contract.Catalog {
	c := contract.Catalog{
		Service: ptr(DescribeService()),
	}
	for ft, f := range s.flows {
		df, ok := f.(contract.DescribableFlow)
		if !ok {
			continue
		}
		desc := df.Describe()
		desc.Type = ft
		c.Flows = append(c.Flows, desc)
	}
	return c
}

func ptr[T any](v T) *T { return &v }

// DescribeService is the canonical answer to "how do I use this library?".
// It returns the service-level descriptor consumed by lib-doc: constructor
// signature with named parameters, public methods, the ports a consumer must
// implement (with their method sets pulled from the interfaces themselves
// via reflection), and a copy-pasteable usage example.
//
// Update this function when:
//   - the constructor signature changes (add/rename a parameter),
//   - a new public method is added to *Service,
//   - a new port is required, or
//   - the example call site drifts from reality.
func DescribeService() contract.ServiceDescriptor {
	return contract.ServiceDescriptor{
		Name:    "DigitalAdvisor",
		Package: "github.com/BMokarzel/try/advice-services/enrollment/digital-advisor",
		Description: "Enrollment facade for the Digital Advisor product. Owns the " +
			"registry of enrollment flows (PI today; VWS/PersonalAdvisor to " +
			"follow as independent product packages), routes use-case calls to " +
			"the correct flow via the orchestrator's FlowType lookup, and " +
			"exposes the contract.Service surface (Init / SubmitStep / GetStatus " +
			"/ Finish / GetPreview). All infrastructure lives behind the ports " +
			"listed below — instantiating the service means wiring concrete " +
			"implementations of those ports.",
		Constructor: contract.ConstructorDescriptor{
			Name:    "New",
			Returns: "*Service",
			Parameters: []contract.ParamDescriptor{
				{Name: "logger", Type: "contract.Logger", Description: "Structured logger. No-op accepted."},
				{Name: "tracer", Type: "contract.Tracer", Description: "Span emitter for tracing. No-op accepted."},
				{Name: "ave", Type: "contract.StepStateRepository", Description: "Persists step state to the AVE backend."},
				{Name: "pm5", Type: "contract.StepStateRepository", Description: "Persists step state to the PM5 backend (partner data)."},
				{Name: "es2", Type: "contract.EligibilityProvider", Description: "Resolves eligibility for the current enrollment."},
				{Name: "vrz", Type: "contract.OrchestratorRepository", Description: "Drives the enrollment lifecycle (Init / Finish / GetStatus / GetFlow)."},
			},
		},
		Methods: []contract.MethodDescriptor{
			{
				Name:        "Init",
				Description: "Starts a new enrollment under the requested FlowType.",
				Signature:   "Init(ctx context.Context, in contract.InitInput) error",
			},
			{
				Name:        "SubmitStep",
				Description: "Submits a payload for a step in the current enrollment's flow.",
				Signature:   "SubmitStep(ctx context.Context, in contract.SubmitStepInput) error",
			},
			{
				Name:        "GetStatus",
				Description: "Returns the current enrollment status.",
				Signature:   "GetStatus(ctx context.Context) (contract.EnrollmentStatus, error)",
			},
			{
				Name:        "Finish",
				Description: "Closes the current enrollment via its flow.",
				Signature:   "Finish(ctx context.Context) error",
			},
			{
				Name:        "GetPreview",
				Description: "Renders the step's currently saved state for a resume/review screen.",
				Signature:   "GetPreview(ctx context.Context, in contract.GetPreviewInput) (contract.StepPreview, error)",
			},
		},
		Ports: []contract.PortDescriptor{
			describePort("Logger", "contract.Logger",
				"Structured logger. Wire zap/zerolog/etc. in production; tests can pass a no-op.",
				(*contract.Logger)(nil)),
			describePort("Tracer", "contract.Tracer",
				"Emits spans for cross-cutting tracing. OTel adapter expected in production.",
				(*contract.Tracer)(nil)),
			describePort("StepStateRepository", "contract.StepStateRepository",
				"Persists per-step payload. Two distinct instances are needed at construction time (AVE and PM5).",
				(*contract.StepStateRepository)(nil)),
			describePort("EligibilityProvider", "contract.EligibilityProvider",
				"Read-only check of whether the current enrollment may proceed.",
				(*contract.EligibilityProvider)(nil)),
			describePort("OrchestratorRepository", "contract.OrchestratorRepository",
				"Drives the enrollment lifecycle calls (Init, Finish, GetStatus, GetFlow) on the upstream orchestrator.",
				(*contract.OrchestratorRepository)(nil)),
		},
		UsageExample: usageExample,
	}
}

// describePort builds a PortDescriptor by reflecting an interface type for
// its method set. The ifacePtr argument is a nil *Interface (e.g.
// `(*contract.Logger)(nil)`) — the cheapest way to hand reflection an
// interface type without an instance.
func describePort(name, typeName, description string, ifacePtr any) contract.PortDescriptor {
	t := reflect.TypeOf(ifacePtr).Elem()
	methods := make([]contract.MethodDescriptor, 0, t.NumMethod())
	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)
		// m.Type.String() yields "func(arg1, arg2) ret". Replace the leading
		// "func" with the method name so it reads like a Go declaration.
		sig := m.Name + strings.TrimPrefix(m.Type.String(), "func")
		methods = append(methods, contract.MethodDescriptor{
			Name:      m.Name,
			Signature: sig,
		})
	}
	return contract.PortDescriptor{
		Name:        name,
		Type:        typeName,
		Description: description,
		Methods:     methods,
	}
}

const usageExample = `import (
    "context"

    da "github.com/BMokarzel/try/advice-services/enrollment/digital-advisor"
    "github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi"
    "github.com/BMokarzel/try/advice-services/enrollment/digital-advisor/pi/steps"
    "github.com/BMokarzel/try/advice-services/enrollment/contract"
)

func bootstrap(ctx context.Context) error {
    service := da.New(
        myLogger,           // contract.Logger
        myTracer,           // contract.Tracer
        aveRepo, pm5Repo,   // contract.StepStateRepository (×2)
        eligibility,        // contract.EligibilityProvider
        orchestrator,       // contract.OrchestratorRepository
    )

    if err := service.Init(ctx, contract.InitInput{FlowType: pi.FlowType}); err != nil {
        return err
    }

    return service.SubmitStep(ctx, contract.SubmitStepInput{
        StepKey: steps.KeyFinancialProfile,
        Payload: steps.FinancialProfileDetail{
            Name:     "Alice",
            LastName: "Doe",
            Birthday: "1990-04-12",
        },
    })
}`
