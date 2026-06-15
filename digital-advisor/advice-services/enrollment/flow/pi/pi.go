package pi

import (
	financial_profile "github.com/BMokarzel/try/digital-advisor/advice-services/enrollment/flow/pi/steps"
	"github.com/BMokarzel/try/digital-advisor/enrollment"
)

// NewFlow assembles the PI enrollment flow. Adding a new step = constructing
// it here. The Flow returned satisfies the FlowRepository contract once
// wrapped by an adapter that maps enrollment IDs to flow instances.
func NewFlow() *enrollment.Flow {
	return enrollment.NewFlow(
		enrollment.FlowTypePI,
		financial_profile.New(),
	)
}
