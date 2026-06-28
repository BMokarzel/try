import { StepKey } from '../../../contract/step.interface';

/**
 * Canonical step keys for the PI flow. Declared next to the step itself
 * (one constant per step file would also work; collected here while the
 * pack is small) so flow assembly references a single source of truth.
 */
export const KeyFinancialProfile = 'financial_profile' as StepKey;
