import { FlowType } from './flow.interface';
import { StepKey, StepPreview } from './step.interface';

/**
 * IEnrollmentService is the public surface every enrollment product (e.g.
 * DigitalAdvisor, PersonalAdvisor) exposes to its controller layer. It's
 * the application-level facade: each method is a use case.
 *
 * The library is intentionally agnostic to enrollment and user identifiers.
 * Whoever wires the ports (BFF/controller) is expected to scope those
 * identifiers into the concrete adapters — typically via CLS/AsyncLocalStorage
 * populated by middleware. The kernel never sees the IDs.
 */
export interface IEnrollmentService {
  init(input: InitInput): Promise<void>;
  submitStep(input: SubmitStepInput): Promise<void>;
  getStatus(): Promise<EnrollmentStatus>;
  finish(): Promise<void>;
  getPreview(input: GetPreviewInput): Promise<StepPreview>;
}

/**
 * InitInput starts a new enrollment under an explicit flow. The FlowType is
 * chosen by the caller (BFF/controller); the service does not infer it.
 */
export interface InitInput {
  flowType: FlowType;
}

/**
 * SubmitStepInput pushes a step payload into the current enrollment. Payload
 * is `unknown` because each step accepts a different shape; the concrete
 * step narrows internally (Zod parse) and throws `InvalidPayloadError` on
 * mismatch.
 */
export interface SubmitStepInput {
  stepKey: StepKey;
  payload: unknown;
}

/**
 * GetPreviewInput asks a step to render what is currently saved (a
 * "show me what I submitted" query). Useful for resume flows and review
 * screens.
 */
export interface GetPreviewInput {
  stepKey: StepKey;
}

/**
 * EnrollmentStatus is the kernel's view of where an enrollment stands.
 * Concrete fields are intentionally minimal here; richer status payloads
 * can be carried by product-specific extensions.
 */
export interface EnrollmentStatus {
  // Intentionally empty for now — matches Go's contract.EnrollmentStatus{}.
}
