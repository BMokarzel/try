import { Injectable } from '@nestjs/common';
import { ClsService } from 'nestjs-cls';

import { StepStateRepository } from '../../advice-services/enrollment/contract/repositories.interface';
import { StepKey } from '../../advice-services/enrollment/contract/step.interface';

/**
 * In-memory `StepStateRepository` for tests and local dev. State is
 * partitioned by `enrollmentId` (read from CLS) so two parallel test
 * cases don't see each other's data.
 *
 * Each instance is its own backend — instantiate twice in a module to
 * model AVE and PM5 as separate stores.
 */
@Injectable()
export class InMemoryStepStateRepository implements StepStateRepository {
  private readonly store = new Map<string, Map<StepKey, unknown>>();

  constructor(private readonly cls: ClsService) {}

  async get(stepKey: StepKey): Promise<unknown> {
    const bucket = this.store.get(this.requireEnrollmentId());
    return bucket?.get(stepKey) ?? null;
  }

  async save(stepKey: StepKey, payload: unknown): Promise<void> {
    const id = this.requireEnrollmentId();
    let bucket = this.store.get(id);
    if (!bucket) {
      bucket = new Map();
      this.store.set(id, bucket);
    }
    bucket.set(stepKey, payload);
  }

  private requireEnrollmentId(): string {
    const id = this.cls.get<string | undefined>('enrollmentId');
    if (!id) {
      throw new Error('enrollmentId missing from CLS (request middleware not wired?)');
    }
    return id;
  }
}
