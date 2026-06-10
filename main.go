package main

import (
	"errors"
	"fmt"
)

// =====================================================
// Inputs
// =====================================================

type StepInput struct {
	Type string
	Data map[string]any
}

// =====================================================
// Step layer
// =====================================================

type EnrollmentStep interface {
	Validate(input StepInput) error
	Submit() error
}

type Step struct {
	Type       string
	Repository EnrollmentRepository
}

func NewStep(stepType string, r EnrollmentRepository) *Step {
	return &Step{Type: stepType, Repository: r}
}

func (s *Step) Validate(input StepInput) error {
	if input.Type != s.Type {
		return fmt.Errorf("step %q cannot handle input of type %q", s.Type, input.Type)
	}
	return nil
}

func (s *Step) Submit() error {
	return s.Repository.Submit()
}

// =====================================================
// Repository layer
// =====================================================

type EnrollmentRepository interface {
	Submit() error
}

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Submit() error {
	return nil
}

// =====================================================
// Orchestrator layer
// =====================================================

type OrchestratorEngine interface {
	GetSteps() []EnrollmentStep
	Current() (EnrollmentStep, error)
	Advance() error
	Init() error
	Finish() error
}

type Orchestrator struct {
	steps  []EnrollmentStep
	cursor int
	done   bool
}

func NewOrchestrator(steps []EnrollmentStep) *Orchestrator {
	return &Orchestrator{steps: steps}
}

func (o *Orchestrator) GetSteps() []EnrollmentStep { return o.steps }

func (o *Orchestrator) Current() (EnrollmentStep, error) {
	if o.done {
		return nil, errors.New("enrollment is already finished")
	}
	if o.cursor >= len(o.steps) {
		return nil, errors.New("no current step")
	}
	return o.steps[o.cursor], nil
}

func (o *Orchestrator) Advance() error {
	if o.done {
		return errors.New("enrollment is already finished")
	}
	if o.cursor >= len(o.steps)-1 {
		return o.Finish()
	}
	o.cursor++
	return nil
}

func (o *Orchestrator) Init() error {
	o.cursor = 0
	o.done = false
	return nil
}

func (o *Orchestrator) Finish() error {
	o.done = true
	return nil
}

// =====================================================
// Flow — define os steps de cada tipo de enrollment
// =====================================================

type Flow interface {
	Type() string
	Steps(repo EnrollmentRepository) []EnrollmentStep
}

type PersonalFlow struct{}

func (PersonalFlow) Type() string { return "personal" }
func (PersonalFlow) Steps(repo EnrollmentRepository) []EnrollmentStep {
	return []EnrollmentStep{
		NewStep("personal_info", repo),
		NewStep("address", repo),
		NewStep("payment", repo),
	}
}

type BusinessFlow struct{}

func (BusinessFlow) Type() string { return "business" }
func (BusinessFlow) Steps(repo EnrollmentRepository) []EnrollmentStep {
	return []EnrollmentStep{
		NewStep("company_info", repo),
		NewStep("legal_representative", repo),
		NewStep("partners", repo),
		NewStep("bank_account", repo),
	}
}

// =====================================================
// Enrollment aggregate
// =====================================================

// EnrollmentInterface combina o comportamento de step + orchestrator.
// Service e clientes externos dependem apenas desta abstração.
type EnrollmentInterface interface {
	EnrollmentStep
	OrchestratorEngine
}

// Enrollment costura um Flow (steps de um tipo) com um Orchestrator (controle de ordem).
type Enrollment struct {
	FlowType string
	Engine   OrchestratorEngine
}

func NewEnrollment(flow Flow, repo EnrollmentRepository) *Enrollment {
	return &Enrollment{
		FlowType: flow.Type(),
		Engine:   NewOrchestrator(flow.Steps(repo)),
	}
}

func (e *Enrollment) Validate(input StepInput) error {
	step, err := e.Engine.Current()
	if err != nil {
		return err
	}
	return step.Validate(input)
}

func (e *Enrollment) Submit() error {
	step, err := e.Engine.Current()
	if err != nil {
		return err
	}
	return step.Submit()
}

func (e *Enrollment) GetSteps() []EnrollmentStep       { return e.Engine.GetSteps() }
func (e *Enrollment) Current() (EnrollmentStep, error) { return e.Engine.Current() }
func (e *Enrollment) Advance() error                   { return e.Engine.Advance() }
func (e *Enrollment) Init() error                      { return e.Engine.Init() }
func (e *Enrollment) Finish() error                    { return e.Engine.Finish() }

// =====================================================
// Service — fábrica de enrollments + entry point
// =====================================================

type ServiceInterface interface {
	Start(flowType string) (EnrollmentInterface, error)
	SubmitStep(e EnrollmentInterface, input StepInput) error
}

type Service struct {
	repo  EnrollmentRepository
	flows map[string]Flow
}

func NewService(repo EnrollmentRepository, flows ...Flow) *Service {
	m := make(map[string]Flow, len(flows))
	for _, f := range flows {
		m[f.Type()] = f
	}
	return &Service{repo: repo, flows: m}
}

func (s *Service) Start(flowType string) (EnrollmentInterface, error) {
	flow, ok := s.flows[flowType]
	if !ok {
		return nil, fmt.Errorf("unknown flow type: %q", flowType)
	}
	e := NewEnrollment(flow, s.repo)
	if err := e.Init(); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *Service) SubmitStep(e EnrollmentInterface, input StepInput) error {
	if err := e.Validate(input); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	if err := e.Submit(); err != nil {
		return fmt.Errorf("submit: %w", err)
	}
	return e.Advance()
}

// =====================================================
// main
// =====================================================

func main() {
	repo := NewRepository()
	svc := NewService(repo, PersonalFlow{}, BusinessFlow{})

	run := func(flowType string, inputs []StepInput) {
		fmt.Printf("\n--- starting %s enrollment ---\n", flowType)
		e, err := svc.Start(flowType)
		if err != nil {
			fmt.Println("start:", err)
			return
		}
		for _, in := range inputs {
			if err := svc.SubmitStep(e, in); err != nil {
				fmt.Printf("submit %q: %v\n", in.Type, err)
				return
			}
			fmt.Printf("step %q submitted\n", in.Type)
		}
		fmt.Printf("%s enrollment completed\n", flowType)
	}

	run("personal", []StepInput{
		{Type: "personal_info"},
		{Type: "address"},
		{Type: "payment"},
	})

	run("business", []StepInput{
		{Type: "company_info"},
		{Type: "legal_representative"},
		{Type: "partners"},
		{Type: "bank_account"},
	})
}
