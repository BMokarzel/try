import { Injectable } from '@nestjs/common';
import { Flow } from './flow.entity';
import { Step } from '../entities/step.entity';
import { EnrollmentStep } from '../entities/enrollment-step.entity';
import { EnrollmentRepository } from '../repositories/enrollment.repository';

@Injectable()
export class PersonalFlow extends Flow {
  readonly type = 'personal';

  steps(repo: EnrollmentRepository): EnrollmentStep[] {
    return [
      new Step('personal_info', repo),
      new Step('address', repo),
      new Step('payment', repo),
    ];
  }
}
