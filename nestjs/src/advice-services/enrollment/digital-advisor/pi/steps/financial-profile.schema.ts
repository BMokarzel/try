import { z } from 'zod';

/**
 * Zod schema is the single source of truth for the step's payload: it
 * provides runtime validation (used inside `validate`) and the static
 * TypeScript type via `z.infer`. Concrete steps expose this type so
 * consumers can build inputs without inspecting the schema directly.
 */
export const FinancialProfileSchema = z
  .object({
    name: z.string().min(1, 'name is required'),
    lastName: z.string().min(1, 'lastName is required'),
    birthday: z.string().min(1, 'birthday is required'),
    retirementAge: z.string().optional().default(''),
    taxRegion: z.string().optional().default(''),
    partnerOption: z.boolean().optional().default(false),
    partnerName: z.string().optional().default(''),
    partnerLastName: z.string().optional().default(''),
    partnerBirthday: z.string().optional().default(''),
    partnerRetirementAge: z.string().optional().default(''),
  })
  .strict();

export type FinancialProfileDetail = z.infer<typeof FinancialProfileSchema>;
