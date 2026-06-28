import { InvalidStepKeyError } from './errors';

/**
 * StepKey identifies a step within a flow. Branded string so outer layers
 * (HTTP, CLI) must explicitly convert a raw `string` into a domain identity
 * at the boundary, preventing accidental misuse.
 */
export type StepKey = string & { readonly __brand: 'StepKey' };

/**
 * ParseStepKey validates the surface format of a step key. Whether the key
 * actually exists is decided by the Flow it's looked up in.
 */
export function parseStepKey(s: string): StepKey {
  const trimmed = s.trim();
  if (trimmed === '') {
    throw new InvalidStepKeyError('step key cannot be empty');
  }
  return trimmed as StepKey;
}

/**
 * StepPreview is what a step renders for a "show me what's saved" query.
 * Data is opaque so the concrete payload type can vary per step.
 */
export interface StepPreview<T = unknown> {
  data: T;
}

/**
 * Step is the contract every enrollment step must satisfy. It carries no
 * infrastructure ownership directly — concrete steps receive repositories
 * via their constructor (DI). The interface is a pure transform from
 * payload/state to validation result, submit result, or preview.
 *
 * The kernel sees `unknown` for the payload to stay agnostic; concrete
 * steps narrow internally (typically via Zod parse) and throw
 * `InvalidPayloadError` on mismatch.
 */
export interface Step<TIn = unknown> {
  key(): StepKey;
  validate(payload: unknown): void;
  submit(payload: TIn): Promise<void>;
  preview(): Promise<StepPreview>;
}
