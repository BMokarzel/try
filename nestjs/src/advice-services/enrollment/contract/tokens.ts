/**
 * Injection tokens for the enrollment kernel ports.
 *
 * TypeScript interfaces are erased at runtime, so DI requires a stable runtime
 * identifier per port. Symbols are the cheapest, collision-free option.
 *
 * Each token has a matching interface in `contract/*.interface.ts` — pair them
 * with `@Inject(TOKEN) field: Interface` in consumers.
 */

/** Multi-provider token: every `*FlowModule` registers its flow under this. */
export const FLOWS = Symbol('FLOWS');

/** Drives the enrollment lifecycle (init/finish/getStatus/getFlow). */
export const ORCHESTRATOR_REPO = Symbol('ORCHESTRATOR_REPO');

/** Persists per-step payload. AVE is the primary backend. */
export const STEP_STATE_REPO_AVE = Symbol('STEP_STATE_REPO_AVE');

/** Persists per-step payload. PM5 is the partner-data backend. */
export const STEP_STATE_REPO_PM5 = Symbol('STEP_STATE_REPO_PM5');

/** Read-only eligibility check for the current enrollment. */
export const ELIGIBILITY_PROVIDER = Symbol('ELIGIBILITY_PROVIDER');

/** Structured logger port (no-op default acceptable). */
export const LOGGER = Symbol('LOGGER');

/** Span emitter for tracing (no-op default acceptable). */
export const TRACER = Symbol('TRACER');
