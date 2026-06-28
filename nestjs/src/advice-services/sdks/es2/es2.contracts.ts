/**
 * Wire-level types for the ES2 eligibility endpoint. Kept opaque
 * (placeholder objects) to mirror the Go SDK stub — actual fields come
 * in when ES2's contract is published.
 *
 * Translation to the kernel's `Eligibility` (from `repositories.interface`)
 * happens inside `Es2Sdk.check()` so the kernel never sees ES2-specific
 * shapes.
 */
export interface ES2EvaluateResponse {
  client: Record<string, unknown>;
  account: Record<string, unknown>;
  plan: Record<string, unknown>;
  // Reasons array is hypothetical; refine when ES2 contract lands.
  ineligibilityReasons?: string[];
}

export interface Es2Config {
  evaluateUrl: string;
  /** Optional timeout override for this endpoint specifically. */
  timeoutMs?: number;
}

export const ES2_CONFIG = Symbol('ES2_CONFIG');
