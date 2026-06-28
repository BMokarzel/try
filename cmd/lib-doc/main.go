// Command lib-doc generates docs/lib-contract.json — a machine-readable
// snapshot of the Digital Advisor enrollment tree: every registered flow,
// every step inside each flow, and the JSON Schema of each step's
// input/output payload.
//
// The tree comes from the real digitaladvisor.New() construction; the
// generator wires no-op stubs for every infrastructure port (logger, tracer,
// repositories) so nothing reaches out of process. There is NO hand-curated
// catalog here — adding a step in a flow pack makes it appear automatically,
// as long as the step implements contract.Describable and the flow
// implements contract.DescribableFlow.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"reflect"

	"github.com/invopop/jsonschema"

	"github.com/BMokarzel/try/advice-services/enrollment/contract"
	"github.com/BMokarzel/try/advice-services/enrollment/digital-advisor"
)

const outputPath = "docs/lib-contract.json"

// ---- Output shape ---------------------------------------------------------

type contractOutput struct {
	Generator string                        `json:"generator"`
	Service   *contract.ServiceDescriptor   `json:"service,omitempty"`
	Flows     []flowDoc                     `json:"flows"`
	Schemas   map[string]*jsonschema.Schema `json:"schemas"`
}

type flowDoc struct {
	Type        string    `json:"type"`
	Title       string    `json:"title,omitempty"`
	Description string    `json:"description,omitempty"`
	Steps       []stepDoc `json:"steps"`
}

type stepDoc struct {
	Key         string `json:"key"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Input       string `json:"input"`  // key into top-level schemas map
	Output      string `json:"output"` // key into top-level schemas map
}

// ---- No-op stubs ---------------------------------------------------------
// Satisfy every infrastructure port the digitaladvisor constructor needs.
// Nothing here should ever be called in anger; reflection only inspects
// types, it does not invoke step methods.

type noopLogger struct{}

func (noopLogger) Info(context.Context, string, ...any)         {}
func (noopLogger) Error(context.Context, string, error, ...any) {}

type noopSpan struct{}

func (noopSpan) End()              {}
func (noopSpan) RecordError(error) {}

type noopTracer struct{}

func (noopTracer) Start(ctx context.Context, _ string) (context.Context, contract.Span) {
	return ctx, noopSpan{}
}

type noopStepStateRepo struct{}

func (noopStepStateRepo) Get(context.Context, contract.StepKey) (any, error) {
	return nil, nil
}
func (noopStepStateRepo) Save(context.Context, contract.StepKey, any) error {
	return nil
}

type noopEligibility struct{}

func (noopEligibility) Check(context.Context) (contract.EligibilityEvaluation, error) {
	return contract.EligibilityEvaluation{}, nil
}

type noopOrchestrator struct{}

func (noopOrchestrator) Init(context.Context, contract.FlowType) error { return nil }
func (noopOrchestrator) Finish(context.Context) error                  { return nil }
func (noopOrchestrator) GetStatus(context.Context) (*contract.EnrollmentStatus, error) {
	return nil, nil
}
func (noopOrchestrator) GetFlow(context.Context) (contract.FlowType, error) {
	return "", nil
}

// --------------------------------------------------------------------------

func main() {
	svc := digitaladvisor.New(
		noopLogger{},
		noopTracer{},
		noopStepStateRepo{},
		noopStepStateRepo{},
		noopEligibility{},
		noopOrchestrator{},
	)

	catalog := svc.Describe()
	if len(catalog.Flows) == 0 {
		log.Println("warn: Service.Describe() returned 0 flows — none of the registered flows implement contract.DescribableFlow")
	}

	reflector := &jsonschema.Reflector{
		DoNotReference: true, // inline structs — simpler for the UI to render
	}

	out := contractOutput{
		Generator: "cmd/lib-doc",
		Service:   catalog.Service,
		Flows:     make([]flowDoc, 0, len(catalog.Flows)),
		Schemas:   make(map[string]*jsonschema.Schema),
	}

	totalSteps := 0
	for _, f := range catalog.Flows {
		fd := flowDoc{
			Type:        string(f.Type),
			Title:       f.Title,
			Description: f.Description,
			Steps:       make([]stepDoc, 0, len(f.Steps)),
		}

		for _, s := range f.Steps {
			inputName, err := registerSchema(reflector, out.Schemas, s.Input)
			if err != nil {
				log.Printf("warn: input schema for step %q in flow %q: %v", s.Key, f.Type, err)
				continue
			}
			outputName, err := registerSchema(reflector, out.Schemas, s.Output)
			if err != nil {
				log.Printf("warn: output schema for step %q in flow %q: %v", s.Key, f.Type, err)
				continue
			}
			fd.Steps = append(fd.Steps, stepDoc{
				Key:         string(s.Key),
				Title:       s.Title,
				Description: s.Description,
				Input:       inputName,
				Output:      outputName,
			})
			totalSteps++
		}

		out.Flows = append(out.Flows, fd)
	}

	body, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}
	if err := os.MkdirAll("docs", 0o755); err != nil {
		log.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(outputPath, body, 0o644); err != nil {
		log.Fatalf("write %s: %v", outputPath, err)
	}
	fmt.Printf("wrote %s — %d flow(s), %d step(s), %d shared schema(s)\n",
		outputPath, len(out.Flows), totalSteps, len(out.Schemas))
}

// registerSchema reflects a zero-valued instance into a JSON Schema and
// stores it under the Go type's name in the shared schemas map. Step entries
// then reference it by name, so types reused across steps get deduplicated.
func registerSchema(r *jsonschema.Reflector, schemas map[string]*jsonschema.Schema, v any) (string, error) {
	if v == nil {
		return "", fmt.Errorf("nil value")
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	name := t.Name()
	if name == "" {
		return "", fmt.Errorf("anonymous type %s", t.String())
	}
	if _, exists := schemas[name]; !exists {
		schemas[name] = r.ReflectFromType(t)
	}
	return name, nil
}
