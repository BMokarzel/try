import { Test } from '@nestjs/testing';
import { ClsModule, ClsService } from 'nestjs-cls';

import {
  InvalidPayloadError,
  StepNotFoundError,
  UnknownFlowTypeError,
} from '../advice-services/enrollment/contract/errors';
import { FlowType } from '../advice-services/enrollment/contract/flow.interface';
import {
  ELIGIBILITY_PROVIDER,
  ORCHESTRATOR_REPO,
  STEP_STATE_REPO_AVE,
  STEP_STATE_REPO_PM5,
} from '../advice-services/enrollment/contract/tokens';
import { PiFlowModule, PI_FLOW } from '../advice-services/enrollment/digital-advisor/pi/pi-flow.module';
import { PiFlowType } from '../advice-services/enrollment/digital-advisor/pi/pi.flow';
import {
  KeyFinancialProfile,
} from '../advice-services/enrollment/digital-advisor/pi/steps/keys';
import { EnrollmentModule } from '../advice-services/enrollment/enrollment.module';
import { EnrollmentService } from '../advice-services/enrollment/enrollment.service';
import { InMemoryOrchestratorRepository } from '../infrastructure/in-memory/in-memory-orchestrator.repository';
import { InMemoryStepStateRepository } from '../infrastructure/in-memory/in-memory-step-state.repository';

/**
 * Smoke test for the enrollment library composed end-to-end against
 * in-memory adapters. Confirms that:
 *   - the facade routes `init` / `submitStep` / `getPreview` to the
 *     correct flow via the per-pack token registry;
 *   - Zod validation in `FinancialProfileStep` surfaces as
 *     `InvalidPayloadError`;
 *   - unknown step keys surface as `StepNotFoundError`;
 *   - unknown flow types at init surface as `UnknownFlowTypeError`.
 */
describe('EnrollmentService (in-memory composition)', () => {
  let service: EnrollmentService;
  let cls: ClsService;

  beforeEach(async () => {
    const moduleRef = await Test.createTestingModule({
      imports: [
        ClsModule.forRoot({ global: true }),
        EnrollmentModule.forRoot({
          flows: [{ module: PiFlowModule, token: PI_FLOW }],
          orchestrator: {
            provide: ORCHESTRATOR_REPO,
            useClass: InMemoryOrchestratorRepository,
          },
          // Two separate instances model AVE and PM5 as distinct backends.
          stepStateAve: {
            provide: STEP_STATE_REPO_AVE,
            useClass: InMemoryStepStateRepository,
          },
          stepStatePm5: {
            provide: STEP_STATE_REPO_PM5,
            useClass: InMemoryStepStateRepository,
          },
          // Eligibility is unused by the PI flow today but the kernel
          // still requires a provider for the port.
          eligibility: {
            provide: ELIGIBILITY_PROVIDER,
            useValue: { check: async () => ({ eligible: true, reasons: [] }) },
          },
        }),
      ],
    }).compile();

    service = moduleRef.get(EnrollmentService);
    cls = moduleRef.get(ClsService);
  });

  const validPayload = {
    name: 'Alice',
    lastName: 'Doe',
    birthday: '1990-04-12',
  };

  it('completes the happy path: init → submit → preview', async () => {
    await cls.run(async () => {
      cls.set('enrollmentId', 'enr-1');

      await service.init({ flowType: PiFlowType });
      await service.submitStep({ stepKey: KeyFinancialProfile, payload: validPayload });

      const preview = await service.getPreview({ stepKey: KeyFinancialProfile });
      expect(preview.data).toMatchObject({ name: 'Alice', lastName: 'Doe', birthday: '1990-04-12' });
    });
  });

  it('rejects an invalid payload with InvalidPayloadError', async () => {
    await cls.run(async () => {
      cls.set('enrollmentId', 'enr-2');
      await service.init({ flowType: PiFlowType });

      await expect(
        service.submitStep({
          stepKey: KeyFinancialProfile,
          payload: { name: '', lastName: 'Doe', birthday: '' },
        }),
      ).rejects.toBeInstanceOf(InvalidPayloadError);
    });
  });

  it('rejects an unknown step key with StepNotFoundError', async () => {
    await cls.run(async () => {
      cls.set('enrollmentId', 'enr-3');
      await service.init({ flowType: PiFlowType });

      await expect(
        service.submitStep({ stepKey: 'does_not_exist' as never, payload: {} }),
      ).rejects.toBeInstanceOf(StepNotFoundError);
    });
  });

  it('rejects an unknown flow type at init with UnknownFlowTypeError', async () => {
    await cls.run(async () => {
      cls.set('enrollmentId', 'enr-4');
      await expect(
        service.init({ flowType: 'unknown_flow' as FlowType }),
      ).rejects.toBeInstanceOf(UnknownFlowTypeError);
    });
  });
});
