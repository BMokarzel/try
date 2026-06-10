import { EnrollmentStep } from '../entities/enrollment-step.entity';
import { EnrollmentRepository } from '../repositories/enrollment.repository';

export abstract class Flow {
  abstract readonly type: string;
  abstract steps(repo: EnrollmentRepository): EnrollmentStep[];
}

// Token de DI para o array de Flows registrados no módulo.
export const FLOWS = Symbol('FLOWS');
