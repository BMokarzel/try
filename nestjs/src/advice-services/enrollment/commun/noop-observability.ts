import { Logger, Span, Tracer } from '../contract/observability.interface';

/**
 * No-op observability defaults. Used as the `useValue` fallback in
 * `EnrollmentModule.forRoot` when the consumer does not provide a real
 * logger/tracer.
 *
 * Exported as const objects (not classes) so they have zero allocation
 * cost beyond the singleton itself and cannot be accidentally subclassed.
 */

export const NoopLogger: Logger = {
  info: () => undefined,
  warn: () => undefined,
  error: () => undefined,
  debug: () => undefined,
};

const noopSpan: Span = {
  end: () => undefined,
  setAttribute: () => undefined,
  recordError: () => undefined,
};

export const NoopTracer: Tracer = {
  startSpan: () => noopSpan,
};
