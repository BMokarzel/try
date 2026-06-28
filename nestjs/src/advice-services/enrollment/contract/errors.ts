/**
 * Kernel sentinel errors.
 *
 * Mirror of `advice-services/enrollment/commun/errors.go`. Each error is a
 * class so consumers can `instanceof`-match at the boundary (e.g. an HTTP
 * ExceptionFilter mapping them to status codes).
 *
 * The kernel throws these; translation to transport-level responses is the
 * BFF's job.
 */

export class EnrollmentError extends Error {
  constructor(message: string, options?: { cause?: unknown }) {
    super(message);
    this.name = this.constructor.name;
    if (options?.cause !== undefined) {
      (this as { cause?: unknown }).cause = options.cause;
    }
  }
}

export class StepNotFoundError extends EnrollmentError {}

export class InvalidPayloadError extends EnrollmentError {}

export class UnknownFlowTypeError extends EnrollmentError {}

export class InvalidStepKeyError extends EnrollmentError {}

export class InvalidStatusError extends EnrollmentError {}
