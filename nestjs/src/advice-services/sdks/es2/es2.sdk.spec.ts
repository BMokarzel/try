import { HttpService } from '@nestjs/axios';
import { AxiosResponse } from 'axios';
import { of, throwError } from 'rxjs';

import { NoopLogger } from '../../enrollment/commun/noop-observability';
import { ES2EvaluateResponse, Es2Config } from './es2.contracts';
import { Es2Sdk } from './es2.sdk';

/**
 * Unit test for the ES2 adapter. Verifies translation of the wire-level
 * response into the kernel's Eligibility, and the fail-closed behaviour
 * when the HTTP call rejects.
 */
describe('Es2Sdk', () => {
  const config: Es2Config = { evaluateUrl: 'https://es2.example/evaluate' };

  function makeSdk(http: Partial<HttpService>): Es2Sdk {
    return new Es2Sdk(http as HttpService, config, NoopLogger);
  }

  function ok(data: ES2EvaluateResponse): AxiosResponse<ES2EvaluateResponse> {
    return {
      data,
      status: 200,
      statusText: 'OK',
      headers: {},
      config: { headers: {} as never },
    };
  }

  it('returns eligible=true when ES2 response has no ineligibility reasons', async () => {
    const http: Partial<HttpService> = {
      get: jest.fn().mockReturnValue(of(ok({ client: {}, account: {}, plan: {} }))),
    };
    const sdk = makeSdk(http);

    const result = await sdk.check();

    expect(result).toEqual({ eligible: true, reasons: [] });
    expect(http.get).toHaveBeenCalledWith(config.evaluateUrl, { timeout: undefined });
  });

  it('returns eligible=false with reasons when ES2 reports ineligibility', async () => {
    const http: Partial<HttpService> = {
      get: jest
        .fn()
        .mockReturnValue(
          of(ok({ client: {}, account: {}, plan: {}, ineligibilityReasons: ['minor', 'kyc_pending'] })),
        ),
    };
    const sdk = makeSdk(http);

    const result = await sdk.check();

    expect(result).toEqual({ eligible: false, reasons: ['minor', 'kyc_pending'] });
  });

  it('fails closed with eligible=false when the HTTP call errors', async () => {
    const http: Partial<HttpService> = {
      get: jest.fn().mockReturnValue(throwError(() => new Error('network'))),
    };
    const sdk = makeSdk(http);

    const result = await sdk.check();

    expect(result).toEqual({ eligible: false, reasons: ['es2_unavailable'] });
  });
});
