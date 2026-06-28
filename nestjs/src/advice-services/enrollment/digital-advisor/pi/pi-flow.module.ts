import { Module } from '@nestjs/common';

import { PiFlow } from './pi.flow';
import { FinancialProfileStep } from './steps/financial-profile.step';

/**
 * PI_FLOW is this pack's public token. `EnrollmentModule.forRoot` collects
 * tokens like this one across all imported flow modules and aggregates
 * them into the `FLOWS` registry via a factory.
 *
 * Nest does not support Angular-style multi-providers, so the per-pack
 * token + aggregator factory is the idiomatic substitute.
 */
export const PI_FLOW = Symbol('PI_FLOW');

/**
 * PiFlowModule registers the PI flow pack with the kernel.
 *
 * Importing this module in `EnrollmentModule.forRoot({ flows: [{ module:
 * PiFlowModule, token: PI_FLOW }] })` activates the pack.
 */
@Module({
  providers: [
    FinancialProfileStep,
    PiFlow,
    { provide: PI_FLOW, useExisting: PiFlow },
  ],
  exports: [PI_FLOW],
})
export class PiFlowModule {}
