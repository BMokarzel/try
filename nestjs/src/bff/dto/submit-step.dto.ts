import { z } from 'zod';

/**
 * Zod schema for `POST /enrollment/steps/:stepKey`. Payload is `unknown` —
 * each step has its own schema applied inside the step itself (see
 * `FinancialProfileStep.validate`).
 */
export const SubmitStepDtoSchema = z
  .object({
    payload: z.unknown(),
  })
  .strict();

export type SubmitStepDto = z.infer<typeof SubmitStepDtoSchema>;
