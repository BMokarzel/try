import { StepKey, StepPreview } from './step.interface';
import { EnrollmentStatus } from './service.interface';

/**
 * FlowType identifies a concrete enrollment flow (e.g. "pi", "vws"). The
 * kernel intentionally does NOT enumerate known flow types — each domain
 * pack declares its own const. Parsing a string into a FlowType is the
 * BFF's job, since only the BFF knows which packs it imported.
 */
export type FlowType = string & { readonly __brand: 'FlowType' };

/**
 * EnrollmentFlow is the orchestration unit a product pack exposes. The
 * service (facade) holds one EnrollmentFlow per registered FlowType and
 * delegates use-case calls to it once a flow has been resolved for the
 * current enrollment.
 *
 * Implementations expose their `type` as a readonly property so the
 * facade can index the registry by it without a separate lookup.
 */
export interface EnrollmentFlow {
  readonly type: FlowType;
  init(): Promise<void>;
  finish(): Promise<void>;
  getStatus(): Promise<EnrollmentStatus | null>;
  submitStep(stepKey: StepKey, payload: unknown): Promise<void>;
  getPreview(stepKey: StepKey): Promise<StepPreview>;
}
