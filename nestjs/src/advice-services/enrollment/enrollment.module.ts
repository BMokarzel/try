import { DynamicModule, InjectionToken, Module, Provider, Type } from '@nestjs/common';

import { NoopLogger, NoopTracer } from './commun/noop-observability';
import { EnrollmentFlow } from './contract/flow.interface';
import {
  ELIGIBILITY_PROVIDER,
  FLOWS,
  LOGGER,
  ORCHESTRATOR_REPO,
  STEP_STATE_REPO_AVE,
  STEP_STATE_REPO_PM5,
  TRACER,
} from './contract/tokens';
import { EnrollmentService } from './enrollment.service';

/**
 * A flow registration pair. Each `*FlowModule` exports an `InjectionToken`
 * bound to its flow instance; the BFF passes both here so this module can
 * import the right pack and aggregate the right tokens.
 */
export interface FlowRegistration {
  module: Type<unknown>;
  token: InjectionToken;
}

/**
 * Options accepted by `EnrollmentModule.forRoot`. The BFF wires concrete
 * providers for every required port; observability ports default to no-op
 * if omitted.
 *
 * Required port providers (orchestrator, stepStateAve, stepStatePm5,
 * eligibility) are passed directly so the BFF can choose between
 * `useClass`, `useExisting`, `useFactory`, etc. without this module
 * dictating the shape.
 */
export interface EnrollmentModuleOptions {
  flows: FlowRegistration[];
  orchestrator: Provider;
  stepStateAve: Provider;
  stepStatePm5: Provider;
  eligibility: Provider;
  /** Optional. Defaults to a no-op logger. */
  logger?: Provider;
  /** Optional. Defaults to a no-op tracer. */
  tracer?: Provider;
  /** Optional. Extra modules whose exports are needed by the providers above. */
  imports?: NonNullable<DynamicModule['imports']>;
}

/**
 * EnrollmentModule is the composition root for the enrollment library.
 * Consumers (BFFs) call `forRoot` once at bootstrap; the result wires
 * the facade (`EnrollmentService`) on top of the imported flow packs
 * and the port providers.
 *
 * The dynamic module is `global: true` so the port tokens registered
 * here become visible to nested flow modules (PiFlowModule, etc.)
 * without each one having to import EnrollmentModule (which would be
 * circular). This is the idiomatic Nest solution to the "shared ports"
 * problem since Nest has no multi-provider primitive.
 *
 * Since Nest has no multi-provider primitive either, the `FLOWS` token
 * is built by a factory that takes each per-pack token as an injection
 * dependency and returns them as an array. Adding a new pack = one
 * extra entry in `flows`.
 */
@Module({})
export class EnrollmentModule {
  static forRoot(options: EnrollmentModuleOptions): DynamicModule {
    const loggerProvider: Provider = options.logger ?? { provide: LOGGER, useValue: NoopLogger };
    const tracerProvider: Provider = options.tracer ?? { provide: TRACER, useValue: NoopTracer };

    const flowTokens = options.flows.map((f) => f.token);
    const flowsAggregator: Provider = {
      provide: FLOWS,
      useFactory: (...flows: EnrollmentFlow[]) => flows,
      inject: flowTokens,
    };

    return {
      module: EnrollmentModule,
      global: true,
      imports: [...(options.imports ?? []), ...options.flows.map((f) => f.module)],
      providers: [
        EnrollmentService,
        flowsAggregator,
        options.orchestrator,
        options.stepStateAve,
        options.stepStatePm5,
        options.eligibility,
        loggerProvider,
        tracerProvider,
      ],
      exports: [
        EnrollmentService,
        ORCHESTRATOR_REPO,
        STEP_STATE_REPO_AVE,
        STEP_STATE_REPO_PM5,
        ELIGIBILITY_PROVIDER,
        LOGGER,
        TRACER,
      ],
    };
  }
}
