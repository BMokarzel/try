import { Injectable } from '@nestjs/common';
import { Flow } from './flow.entity';
import { Step } from '../entities/step.entity';
import { EnrollmentStep } from '../entities/enrollment-step.entity';
import { EnrollmentRepository } from '../repositories/enrollment.repository';

@Injectable()
export class BusinessFlow extends Flow {
  readonly type = 'business';

  steps(repo: EnrollmentRepository): EnrollmentStep[] {
    return [
      new Step('company_info', repo),
      new Step('legal_representative', repo),
      new Step('partners', repo),
      new Step('bank_account', repo),
    ];
  }
}
