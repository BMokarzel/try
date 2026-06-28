import { Inject, Injectable } from '@nestjs/common';

import { StepNotFoundError } from '../../contract/errors';
import { EnrollmentFlow, FlowType } from '../../contract/flow.interface';
import { OrchestratorRepository } from '../../contract/repositories.interface';
import { EnrollmentStatus } from '../../contract/service.interface';
import { Step, StepKey, StepPreview } from '../../contract/step.interface';
import { ORCHESTRATOR_REPO } from '../../contract/tokens';
import { FinancialProfileStep } from './steps/financial-profile.step';

/** This pack's identifier. Each pack declares its own const. */
export const PiFlowType = 'pi' as FlowType;

/**
 * PiFlow is the PI enrollment flow's orchestrator: it owns the step
 * registry and delegates lifecycle calls to the orchestrator repository.
 *
 * Mirror of `digital-advisor/pi/flow.go`. Adding a new step = injecting
 * it in the constructor and inserting into the `steps` map.
 */
@Injectable()
export class PiFlow implements EnrollmentFlow {
  readonly type: FlowType = PiFlowType;

  private readonly steps: Map<StepKey, Step>;

  constructor(
    financialProfile: FinancialProfileStep,
    @Inject(ORCHESTRATOR_REPO) private readonly orchestrator: OrchestratorRepository,
  ) {
    this.steps = new Map<StepKey, Step>([[financialProfile.key(), financialProfile]]);
  }

  /**
   * PI has nothing flow-specific to do here today; this is the seam where
   * eligibility re-checks or pack-local bookkeeping would land.
   */
  async init(): Promise<void> {
    return;
  }

  async finish(): Promise<void> {
    await this.orchestrator.finish();
  }

  async getStatus(): Promise<EnrollmentStatus | null> {
    return this.orchestrator.getStatus();
  }

  async submitStep(stepKey: StepKey, payload: unknown): Promise<void> {
    const step = this.steps.get(stepKey);
    if (!step) {
      throw new StepNotFoundError(`pi: step not found: "${stepKey}"`);
    }
    await step.submit(payload);
  }

  async getPreview(stepKey: StepKey): Promise<StepPreview> {
    const step = this.steps.get(stepKey);
    if (!step) {
      throw new StepNotFoundError(`pi: step not found: "${stepKey}"`);
    }
    return step.preview();
  }
}
