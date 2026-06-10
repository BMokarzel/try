export interface StepInput {
  type: string;
  data?: Record<string, unknown>;
}

export abstract class EnrollmentStep {
  abstract validate(input: StepInput): Promise<void>;
  abstract submit(): Promise<void>;
}
