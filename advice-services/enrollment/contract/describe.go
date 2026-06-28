package contract

// --------------------------------------------------------------------------
// Step-level descriptors
// --------------------------------------------------------------------------

// StepDescriptor is a step's self-description, consumed by the lib-doc
// generator. Input and Output hold zero-valued instances of the concrete
// payload types so the generator can derive a JSON Schema via reflection —
// this is what punches through the type-erasure of `any` on the Step
// interface.
type StepDescriptor struct {
	Key         StepKey
	Title       string
	Description string
	Input       any
	Output      any
}

// Describable is an OPTIONAL contract a Step implements to expose its
// concrete payload types. Steps that do not implement it are skipped by the
// lib-doc generator, keeping documentation opt-in and avoiding a forced
// interface change on Step.
type Describable interface {
	Describe() StepDescriptor
}

// --------------------------------------------------------------------------
// Flow-level descriptors
// --------------------------------------------------------------------------

// FlowDescriptor is a flow's self-description: which flow type it is, a
// human-friendly title/description, and the ordered list of step
// descriptors it contains. Flows produce this by walking their internal
// step registry.
type FlowDescriptor struct {
	Type        FlowType
	Title       string
	Description string
	Steps       []StepDescriptor
}

// DescribableFlow is the flow-level analog of Describable. The kernel asks
// each registered EnrollmentFlow whether it satisfies this; flows that
// don't are skipped by the generator.
type DescribableFlow interface {
	Describe() FlowDescriptor
}

// --------------------------------------------------------------------------
// Service-level descriptors (what a backend dev needs to USE the library)
// --------------------------------------------------------------------------

// ServiceDescriptor describes the library's public entry point — what a
// backend developer needs to know to instantiate and call it. The
// DigitalAdvisor (or any future top-level façade) exposes this via a
// package-level DescribeService() function.
type ServiceDescriptor struct {
	Name         string                `json:"name"`
	Package      string                `json:"package"`
	Description  string                `json:"description,omitempty"`
	Constructor  ConstructorDescriptor `json:"constructor"`
	Methods      []MethodDescriptor    `json:"methods,omitempty"`
	Ports        []PortDescriptor      `json:"ports,omitempty"`
	UsageExample string                `json:"usageExample,omitempty"`
}

// ConstructorDescriptor describes the function that builds the service.
// Parameter names live here (Go reflection drops them) so the generator can
// render an honest call site.
type ConstructorDescriptor struct {
	Name       string            `json:"name"`
	Returns    string            `json:"returns"`
	Parameters []ParamDescriptor `json:"parameters,omitempty"`
}

// ParamDescriptor names a constructor or method parameter and describes
// its role. Type is a human-friendly Go type string (e.g. "contract.Logger").
type ParamDescriptor struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// MethodDescriptor describes a callable on the service or a port interface.
type MethodDescriptor struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Signature   string `json:"signature,omitempty"`
}

// PortDescriptor describes a dependency port — an interface the consumer
// must implement to construct the service. Methods are typically populated
// via reflection on the interface type, so they stay in sync with the
// contract automatically.
type PortDescriptor struct {
	Name        string             `json:"name"`
	Type        string             `json:"type"`
	Description string             `json:"description,omitempty"`
	Methods     []MethodDescriptor `json:"methods,omitempty"`
}

// --------------------------------------------------------------------------
// Aggregate
// --------------------------------------------------------------------------

// Catalog is the aggregate produced by walking the entire DigitalAdvisor:
// the service-level overview plus every registered flow with its described
// steps. It is the single source of truth the lib-doc generator serializes
// to JSON.
type Catalog struct {
	Service *ServiceDescriptor
	Flows   []FlowDescriptor
}
