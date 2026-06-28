import { z } from 'zod';

/**
 * Zod schema for `POST /enrollment`. The controller validates the body
 * with this schema and converts the validated string into the kernel's
 * branded `FlowType`.
 */
export const InitDtoSchema = z
  .object({
    flowType: z.string().min(1, 'flowType is required'),
  })
  .strict();

export type InitDto = z.infer<typeof InitDtoSchema>;
