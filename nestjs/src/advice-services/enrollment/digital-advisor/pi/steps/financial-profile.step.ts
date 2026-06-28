import { Inject, Injectable } from '@nestjs/common';
import { ZodError } from 'zod';

import { InvalidPayloadError } from '../../../contract/errors';
import { Logger } from '../../../contract/observability.interface';
import { StepStateRepository } from '../../../contract/repositories.interface';
import { Step, StepKey, StepPreview } from '../../../contract/step.interface';
import {
  LOGGER,
  STEP_STATE_REPO_AVE,
  STEP_STATE_REPO_PM5,
} from '../../../contract/tokens';
import { FinancialProfileDetail, FinancialProfileSchema } from './financial-profile.schema';
import { KeyFinancialProfile } from './keys';

/**
 * FinancialProfile collects investor (and optional partner) profile data.
 * It persists to two backends (AVE for the primary record, PM5 when a
 * partner is declared) via StepStateRepository ports.
 *
 * Mirrors `digital-advisor/pi/steps/financial-profile.go`.
 */
@Injectable()
export class FinancialProfileStep implements Step<FinancialProfileDetail> {
  constructor(
    @Inject(STEP_STATE_REPO_AVE) private readonly ave: StepStateRepository,
    @Inject(STEP_STATE_REPO_PM5) private readonly pm5: StepStateRepository,
    @Inject(LOGGER) private readonly logger: Logger,
  ) {}

  key(): StepKey {
    return KeyFinancialProfile;
  }

  validate(payload: unknown): void {
    try {
      FinancialProfileSchema.parse(payload);
    } catch (err) {
      if (err instanceof ZodError) {
        throw new InvalidPayloadError(
          `invalid FinancialProfileDetail: ${err.issues.map((i) => i.message).join('; ')}`,
          { cause: err },
        );
      }
      throw err;
    }
  }

  async submit(payload: FinancialProfileDetail): Promise<void> {
    // Parse re-narrows `payload` even when callers respect the type, so an
    // arbitrary `unknown` route (controller) gets the same guarantee.
    const data = this.parseOrThrow(payload);
    try {
      await this.ave.save(this.key(), data);
    } catch (err) {
      this.logger.error('financial_profile: save to AVE failed', err);
      throw err;
    }
    if (data.partnerOption) {
      try {
        await this.pm5.save(this.key(), data);
      } catch (err) {
        this.logger.error('financial_profile: save to PM5 failed', err);
        throw err;
      }
    }
  }

  async preview(): Promise<StepPreview<FinancialProfileDetail>> {
    let raw: unknown;
    try {
      raw = await this.ave.get(this.key());
    } catch (err) {
      this.logger.error('financial_profile: load from AVE failed', err);
      throw err;
    }
    const data = this.parseOrThrow(raw);
    return { data };
  }

  private parseOrThrow(payload: unknown): FinancialProfileDetail {
    try {
      return FinancialProfileSchema.parse(payload);
    } catch (err) {
      if (err instanceof ZodError) {
        throw new InvalidPayloadError(
          `invalid FinancialProfileDetail: ${err.issues.map((i) => i.message).join('; ')}`,
          { cause: err },
        );
      }
      throw err;
    }
  }
}
