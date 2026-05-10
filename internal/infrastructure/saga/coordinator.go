package saga

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// Step defines an individual operation in a Saga.
// It must provide an Action (forward operation) and a Compensation (rollback operation).
type Step interface {
	Action(ctx context.Context) error
	Compensate(ctx context.Context) error
}

// Saga represents a distributed transaction composed of multiple steps.
type Saga struct {
	Name  string
	Steps []Step
	Log   *zap.Logger
}

// NewSaga creates a new empty Saga.
func NewSaga(name string, log *zap.Logger) *Saga {
	return &Saga{
		Name:  name,
		Log:   log,
		Steps: make([]Step, 0),
	}
}

// AddStep appends a step to the saga workflow.
func (s *Saga) AddStep(step Step) {
	s.Steps = append(s.Steps, step)
}

// Execute runs the Saga. If any step fails, it triggers the compensations
// of all previously successful steps in reverse order.
func (s *Saga) Execute(ctx context.Context) error {
	s.Log.Info("Starting saga", zap.String("saga", s.Name))

	// Track successfully executed steps for potential compensation
	executedSteps := make([]Step, 0, len(s.Steps))

	for i, step := range s.Steps {
		if err := step.Action(ctx); err != nil {
			s.Log.Error("Saga step failed, triggering compensations",
				zap.String("saga", s.Name),
				zap.Int("step_index", i),
				zap.Error(err),
			)
			s.compensate(ctx, executedSteps)
			return fmt.Errorf("saga %s failed at step %d: %w", s.Name, i, err)
		}
		executedSteps = append(executedSteps, step)
	}

	s.Log.Info("Saga completed successfully", zap.String("saga", s.Name))
	return nil
}

// compensate rolls back successfully completed steps in reverse order.
func (s *Saga) compensate(ctx context.Context, executedSteps []Step) {
	s.Log.Info("Starting compensations for saga", zap.String("saga", s.Name), zap.Int("steps_to_compensate", len(executedSteps)))

	for i := len(executedSteps) - 1; i >= 0; i-- {
		step := executedSteps[i]
		if err := step.Compensate(ctx); err != nil {
			// In a real distributed saga, a failing compensation is a critical error
			// that requires manual intervention or a dead-letter queue escalation.
			s.Log.Fatal("CRITICAL: Saga compensation failed. Manual intervention required.",
				zap.String("saga", s.Name),
				zap.Int("step_index", i),
				zap.Error(err),
			)
		}
	}

	s.Log.Info("Saga compensation complete", zap.String("saga", s.Name))
}
