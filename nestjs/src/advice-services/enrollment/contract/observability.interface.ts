/**
 * Observability ports. Both are optional in the sense that consumers may
 * wire a no-op implementation (`commun/noop-observability.ts`) and the
 * kernel will function identically — no behaviour depends on these
 * emitting anything.
 *
 * Production wiring is expected to plug zap/zerolog-equivalents (pino,
 * winston) and an OTel-backed tracer.
 */

export interface Logger {
  info(message: string, context?: Record<string, unknown>): void;
  warn(message: string, context?: Record<string, unknown>): void;
  error(message: string, error?: unknown, context?: Record<string, unknown>): void;
  debug(message: string, context?: Record<string, unknown>): void;
}

export interface Span {
  end(): void;
  setAttribute(key: string, value: string | number | boolean): void;
  recordError(error: unknown): void;
}

export interface Tracer {
  startSpan(name: string, attributes?: Record<string, string | number | boolean>): Span;
}
