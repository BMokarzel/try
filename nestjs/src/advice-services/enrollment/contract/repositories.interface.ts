import { FlowType } from './flow.interface';
import { StepKey } from './step.interface';
import { EnrollmentStatus } from './service.interface';

/**
 * OrchestratorRepository drives the enrollment lifecycle in whichever
 * upstream system owns "an enrollment exists / is in progress / is done"
 * (Vortex, a relational table, etc.). It also reports which FlowType the
 * current enrollment is running so the service can route subsequent calls
 * (SubmitStep, GetStatus, ...) to the correct flow.
 *
 * All methods are scoped to "the current enrollment" — the adapter that
 * implements this port knows which enrollment that is, typically via CLS
 * populated by request middleware.
 */
export interface OrchestratorRepository {
  init(flowType: FlowType): Promise<void>;
  finish(): Promise<void>;
  getStatus(): Promise<EnrollmentStatus | null>;
  /**
   * Returns the FlowType associated with the current enrollment so the
   * service can resolve which flow pack to delegate to. Throws
   * `UnknownFlowTypeError` (or a wrapped variant) when no flow is set.
   */
  getFlow(): Promise<FlowType>;
}

/**
 * StepStateRepository persists step-level state (the data each step
 * submits). Keying by StepKey alone keeps step payloads opaque to storage;
 * the "which enrollment owns this state" dimension lives inside the
 * adapter (CLS lookup).
 */
export interface StepStateRepository {
  get(stepKey: StepKey): Promise<unknown>;
  save(stepKey: StepKey, payload: unknown): Promise<void>;
}

/**
 * Eligibility is the read-only verdict returned by `EligibilityProvider`.
 * Reasons are opaque strings the adapter populates from the upstream
 * response; the kernel never inspects them.
 */
export interface Eligibility {
  eligible: boolean;
  reasons: string[];
}

/**
 * EligibilityProvider is the read-only port for "may this enrollment
 * proceed?". Implemented by SDK adapters like `Es2Sdk`.
 */
export interface EligibilityProvider {
  check(): Promise<Eligibility>;
}
