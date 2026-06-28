import { HttpModule } from '@nestjs/axios';
import { DynamicModule, Module, Provider } from '@nestjs/common';

import { ELIGIBILITY_PROVIDER } from '../../enrollment/contract/tokens';
import { Es2Config, ES2_CONFIG } from './es2.contracts';
import { Es2Sdk } from './es2.sdk';

export interface Es2SdkModuleOptions {
  /** Resolves the ES2 config statically or async (env, ConfigService, etc.). */
  config: Provider<Es2Config> | { useValue: Es2Config };
  /** Default HTTP timeout for all ES2 calls. Per-endpoint override via Es2Config. */
  defaultTimeoutMs?: number;
}

/**
 * Es2SdkModule provides the kernel's `ELIGIBILITY_PROVIDER` port via the
 * `Es2Sdk` adapter.
 *
 * `forRoot` accepts the URL/timeout config so the BFF can pull from env,
 * `@nestjs/config`, or wherever. The HTTP timeout is set both at the
 * `HttpModule` level (default for all calls) and per-call inside `Es2Sdk`
 * if `Es2Config.timeoutMs` is provided.
 */
@Module({})
export class Es2SdkModule {
  static forRoot(options: Es2SdkModuleOptions): DynamicModule {
    const configProvider: Provider<Es2Config> =
      'useValue' in options.config && !('provide' in options.config)
        ? { provide: ES2_CONFIG, useValue: options.config.useValue }
        : (options.config as Provider<Es2Config>);

    return {
      module: Es2SdkModule,
      imports: [
        HttpModule.register({
          timeout: options.defaultTimeoutMs ?? 1000,
        }),
      ],
      providers: [
        configProvider,
        Es2Sdk,
        { provide: ELIGIBILITY_PROVIDER, useExisting: Es2Sdk },
      ],
      exports: [ELIGIBILITY_PROVIDER],
    };
  }
}
