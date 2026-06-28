import { Inject, Injectable } from '@nestjs/common';

import { UnknownFlowTypeError } from './contract/errors';
import { EnrollmentFlow, FlowType } from './contract/flow.interface';
import { Logger, Tracer } from './contract/observability.interface';
import { OrchestratorRepository } from './contract/repositories.interface';
import {
  EnrollmentStatus,
  GetPreviewInput,
  IEnrollmentService,
  InitInput,
  SubmitStepInput,
} from './contract/service.interface';
import { StepPreview } from './contract/step.interface';
import { FLOWS, LOGGER, ORCHESTRATOR_REPO, TRACER } from './contract/tokens';

/**
 * EnrollmentService is the product-agnostic facade equivalent to Go's
 * `enrollment/digital-advisor/service.go`. It owns a registry of flows
 * keyed by FlowType (populated from the `FLOWS` multi-provider) and
 * delegates use-case calls to the resolved flow.
 *
 * The service is registered by `EnrollmentModule.forRoot({ flows: [...] })`.
 * Each `*FlowModule` (e.g. `PiFlowModule`) registers itself in the FLOWS
 * multi-provider, so adding a new product pack to a BFF means importing
 * its module — no facade changes.
 */
@Injectable()
export class EnrollmentService implements IEnrollmentService {
  private readonly registry: Map<FlowType, EnrollmentFlow>;

  constructor(
    @Inject(FLOWS) flows: EnrollmentFlow[],
    @Inject(ORCHESTRATOR_REPO) private readonly orchestrator: OrchestratorRepository,
    @Inject(LOGGER) private readonly logger: Logger,
    @Inject(TRACER) private readonly tracer: Tracer,
  ) {
    this.registry = new Map(flows.map((f) => [f.type, f]));
  }

  /**
   * Init starts a new enrollment under the requested flow. The orchestrator
   * records the lifecycle entry; the flow pack runs any product-specific
   * Init hook afterwards.
   */
  async init(input: InitInput): Promise<void> {
    const flow = this.registry.get(input.flowType);
    if (!flow) {
      throw new UnknownFlowTypeError(`unknown flow type: "${input.flowType}"`);
    }
    const span = this.tracer.startSpan('enrollment.init', { flowType: input.flowType });
    try {
      await this.orchestrator.init(input.flowType);
      await flow.init();
    } catch (err) {
      span.recordError(err);
      this.logger.error('enrollment.init failed', err, { flowType: input.flowType });
      throw err;
    } finally {
      span.end();
    }
  }

  /** SubmitStep resolves the current enrollment's flow and forwards the payload. */
  async submitStep(input: SubmitStepInput): Promise<void> {
    const flow = await this.resolveFlow();
    const span = this.tracer.startSpan('enrollment.submitStep', { stepKey: input.stepKey });
    try {
      await flow.submitStep(input.stepKey, input.payload);
    } catch (err) {
      span.recordError(err);
      this.logger.error('enrollment.submitStep failed', err, { stepKey: input.stepKey });
      throw err;
    } finally {
      span.end();
    }
  }

  /** GetStatus returns the orchestrator-backed status via the current flow. */
  async getStatus(): Promise<EnrollmentStatus> {
    const flow = await this.resolveFlow();
    const status = await flow.getStatus();
    return status ?? {};
  }

  /** Finish closes the current enrollment via its flow. */
  async finish(): Promise<void> {
    const flow = await this.resolveFlow();
    await flow.finish();
  }

  /** GetPreview asks the flow's step to render its currently saved state. */
  async getPreview(input: GetPreviewInput): Promise<StepPreview> {
    const flow = await this.resolveFlow();
    return flow.getPreview(input.stepKey);
  }

  /**
   * resolveFlow looks up the EnrollmentFlow for the current enrollment by
   * asking the orchestrator which FlowType it belongs to.
   */
  private async resolveFlow(): Promise<EnrollmentFlow> {
    const flowType = await this.orchestrator.getFlow();
    const flow = this.registry.get(flowType);
    if (!flow) {
      throw new UnknownFlowTypeError(`unknown flow type: "${flowType}"`);
    }
    return flow;
  }
}
