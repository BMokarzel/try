import { EnrollmentStep, StepInput } from './enrollment-step.entity';
import { EnrollmentRepository } from '../repositories/enrollment.repository';

export class Step extends EnrollmentStep {
  constructor(
    public readonly type: string,
    private readonly repository: EnrollmentRepository,
  ) {
    super();
  }

  async validate(input: StepInput): Promise<void> {
    if (input.type !== this.type) {
      throw new Error(
        `step "${this.type}" cannot handle input of type "${input.type}"`,
      );
    }
  }

  async submit(): Promise<void> {
    await this.repository.submit();
  }
}
