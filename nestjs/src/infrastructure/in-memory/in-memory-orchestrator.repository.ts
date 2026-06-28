import { Injectable } from '@nestjs/common';
import { ClsService } from 'nestjs-cls';

import { UnknownFlowTypeError } from '../../advice-services/enrollment/contract/errors';
import { FlowType } from '../../advice-services/enrollment/contract/flow.interface';
import { OrchestratorRepository } from '../../advice-services/enrollment/contract/repositories.interface';
import { EnrollmentStatus } from '../../advice-services/enrollment/contract/service.interface';

interface EnrollmentRecord {
  flowType: FlowType;
  finished: boolean;
}

/**
 * In-memory `OrchestratorRepository` for tests and local dev. The "current
 * enrollment" is identified by an `enrollmentId` read from CLS (populated
 * by request middleware in production; explicitly seeded in tests).
 *
 * Production replacements connect to Vortex / a relational table — the
 * port surface is identical so swapping is just a `useClass` change.
 */
@Injectable()
export class InMemoryOrchestratorRepository implements OrchestratorRepository {
  private readonly enrollments = new Map<string, EnrollmentRecord>();

  constructor(private readonly cls: ClsService) {}

  async init(flowType: FlowType): Promise<void> {
    const id = this.requireEnrollmentId();
    this.enrollments.set(id, { flowType, finished: false });
  }

  async finish(): Promise<void> {
    const id = this.requireEnrollmentId();
    const record = this.enrollments.get(id);
    if (!record) {
      return;
    }
    record.finished = true;
  }

  async getStatus(): Promise<EnrollmentStatus | null> {
    const id = this.requireEnrollmentId();
    return this.enrollments.has(id) ? {} : null;
  }

  async getFlow(): Promise<FlowType> {
    const id = this.requireEnrollmentId();
    const record = this.enrollments.get(id);
    if (!record) {
      throw new UnknownFlowTypeError(`no flow registered for enrollment "${id}"`);
    }
    return record.flowType;
  }

  private requireEnrollmentId(): string {
    const id = this.cls.get<string | undefined>('enrollmentId');
    if (!id) {
      throw new Error('enrollmentId missing from CLS (request middleware not wired?)');
    }
    return id;
  }
}
