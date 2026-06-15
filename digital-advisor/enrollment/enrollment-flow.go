package enrollment

import (
	"errors"
	"strings"
)

type FlowType string

const (
	FlowTypePI  FlowType = "pi"
	FlowTypeVWS FlowType = "vws"
)

var ErrUnknownFlowType = errors.New("unknown flow type")

func ParseFlowType(s string) (FlowType, error) {
	switch FlowType(strings.ToLower(strings.TrimSpace(s))) {
	case FlowTypePI:
		return FlowTypePI, nil
	case FlowTypeVWS:
		return FlowTypeVWS, nil
	default:
		return "", ErrUnknownFlowType
	}
}

// Flow is a collection of Steps keyed by StepKey, with O(1) lookup. It owns
// no state — it's the "what steps exist and how to address them" object.
type Flow struct {
	Type  FlowType
	steps map[StepKey]Step
}

func NewFlow(t FlowType, steps ...Step) *Flow {
	m := make(map[StepKey]Step, len(steps))
	for _, s := range steps {
		m[s.Key()] = s
	}
	return &Flow{Type: t, steps: m}
}

func (f *Flow) Step(k StepKey) (Step, error) {
	s, ok := f.steps[k]
	if !ok {
		return nil, ErrStepNotFound
	}
	return s, nil
}

func (f *Flow) Keys() []StepKey {
	keys := make([]StepKey, 0, len(f.steps))
	for k := range f.steps {
		keys = append(keys, k)
	}
	return keys
}
