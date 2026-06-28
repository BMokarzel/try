import { HttpService } from '@nestjs/axios';
import { Inject, Injectable } from '@nestjs/common';
import { AxiosError } from 'axios';
import { firstValueFrom } from 'rxjs';

import { Logger } from '../../enrollment/contract/observability.interface';
import { Eligibility, EligibilityProvider } from '../../enrollment/contract/repositories.interface';
import { LOGGER } from '../../enrollment/contract/tokens';
import { ES2EvaluateResponse, Es2Config, ES2_CONFIG } from './es2.contracts';

/**
 * Es2Sdk is a concrete `EligibilityProvider` adapter backed by ES2's HTTP
 * endpoint. Mirror of `advice-services/sdks/es2.go`.
 *
 * Translates the ES2 wire-level response into the kernel's `Eligibility`
 * shape so that the kernel never sees ES2-specific fields. Errors from the
 * HTTP layer are logged and surfaced as `Eligibility { eligible: false }`
 * for callers that prefer a "fail closed" semantic; if a different policy
 * is desired the BFF can wrap this provider.
 */
@Injectable()
export class Es2Sdk implements EligibilityProvider {
  constructor(
    private readonly http: HttpService,
    @Inject(ES2_CONFIG) private readonly config: Es2Config,
    @Inject(LOGGER) private readonly logger: Logger,
  ) {}

  async check(): Promise<Eligibility> {
    try {
      const response = await firstValueFrom(
        this.http.get<ES2EvaluateResponse>(this.config.evaluateUrl, {
          timeout: this.config.timeoutMs,
        }),
      );
      return this.toEligibility(response.data);
    } catch (err) {
      const axiosErr = err as AxiosError;
      this.logger.error('es2.check failed', err, {
        url: this.config.evaluateUrl,
        status: axiosErr.response?.status,
      });
      return { eligible: false, reasons: ['es2_unavailable'] };
    }
  }

  /**
   * Maps ES2's response to the kernel's Eligibility. Today eligibility is
   * inferred from the presence of `ineligibilityReasons`; refine once
   * ES2's real contract is available.
   */
  private toEligibility(data: ES2EvaluateResponse): Eligibility {
    const reasons = data.ineligibilityReasons ?? [];
    return { eligible: reasons.length === 0, reasons };
  }
}
