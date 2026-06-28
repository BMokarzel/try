import { MiddlewareConsumer, Module, NestModule } from '@nestjs/common';
import { ClsModule } from 'nestjs-cls';

import { ELIGIBILITY_PROVIDER, ORCHESTRATOR_REPO, STEP_STATE_REPO_AVE, STEP_STATE_REPO_PM5 } from './advice-services/enrollment/contract/tokens';
import { PiFlowModule, PI_FLOW } from './advice-services/enrollment/digital-advisor/pi/pi-flow.module';
import { EnrollmentModule } from './advice-services/enrollment/enrollment.module';
import { EnrollmentController } from './bff/enrollment.controller';
import { RequestContextMiddleware } from './bff/middleware/request-context.middleware';
import { InMemoryOrchestratorRepository } from './infrastructure/in-memory/in-memory-orchestrator.repository';
import { InMemoryStepStateRepository } from './infrastructure/in-memory/in-memory-step-state.repository';

/**
 * AppModule wires the enrollment library for local/dev use:
 *   - `ClsModule` for request-scoped context (enrollmentId/userId);
 *   - In-memory adapters as the orchestrator and step-state backends;
 *   - A stub eligibility provider (the real Es2SdkModule is plugged in
 *     when the BFF runs against a real ES2 endpoint).
 *
 * Replacing the in-memory adapters with real ones is a single `useClass`
 * swap per port.
 */
@Module({
  imports: [
    ClsModule.forRoot({ global: true }),
    EnrollmentModule.forRoot({
      flows: [{ module: PiFlowModule, token: PI_FLOW }],
      orchestrator: { provide: ORCHESTRATOR_REPO, useClass: InMemoryOrchestratorRepository },
      stepStateAve: { provide: STEP_STATE_REPO_AVE, useClass: InMemoryStepStateRepository },
      stepStatePm5: { provide: STEP_STATE_REPO_PM5, useClass: InMemoryStepStateRepository },
      eligibility: {
        provide: ELIGIBILITY_PROVIDER,
        useValue: { check: async () => ({ eligible: true, reasons: [] }) },
      },
    }),
  ],
  controllers: [EnrollmentController],
})
export class AppModule implements NestModule {
  configure(consumer: MiddlewareConsumer): void {
    consumer.apply(RequestContextMiddleware).forRoutes('*');
  }
}
