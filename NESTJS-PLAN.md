  # Plano: porta da lib `advice-services` para NestJS

## Context

A lib Go em `advice-services/` define um kernel de enrollment agnóstico de produto (`enrollment/contract/`), uma facade por produto (`enrollment/digital-advisor/service.go`) que registra packs de flow (`pi/`), steps tipados, e SDKs adapter (`sdks/es2.go`). Este plano descreve a portabilidade para NestJS preservando o desenho **ports & adapters** e o **registry de flows por produto**, usando os mecanismos idiomáticos do framework: `InjectionToken`, dynamic modules (`forRoot`), multi-providers, `nestjs-cls` para contexto, `Reflector` para describe.

A árvore-alvo vive em `nestjs/` no root do repo, isolada do código Go. Cada etapa é fechada (compila + testa), curta o suficiente para caber numa única janela de sessão, e referencia este plano como ponto de retomada.

**Decisões já tomadas:**
- Kernel TS espelha 1:1 `enrollment/contract/` em Go (interfaces puras, sem decorators Nest).
- Cada port = `interface` TS + `Symbol` token (TS apaga interfaces em runtime).
- Registry de flows via **per-pack token + factory aggregator** (Nest NÃO tem multi-provider nativo como Angular). Cada `*FlowModule` exporta seu próprio token (`PI_FLOW`, `VWS_FLOW`); `EnrollmentModule.forRoot` recebe `flows: { module, token }[]` e constrói o `FLOWS` via `useFactory` cujo `inject` são todos os tokens.
- Composição do BFF via `EnrollmentModule.forRoot({ flows: [{ module: PiFlowModule, token: PI_FLOW }, ...] })`.
- Request scoping (enrollmentId/userId) por `nestjs-cls`, NÃO via parâmetro — kernel não vê IDs (espelha `context.Context` Go).
- Validação de payload por **Zod** (schema = source of truth de tipo + validação).
- Erros do kernel = classes `Error`; tradução para HTTP só no boundary (ExceptionFilter).
- Observability (`Logger`, `Tracer`) como tokens com default no-op via `useValue`.
- Escopo desta iteração: **só enrollment + pack PI + SDK ES2**. `offers/` e demais packs depois.

## Árvore-alvo

```
nestjs/
  package.json
  tsconfig.json
  nest-cli.json
  src/
    main.ts
    app.module.ts
    advice-services/
      enrollment/
        contract/                              # kernel — sem decorators Nest
          tokens.ts                            # symbols: FLOWS, ORCHESTRATOR_REPO, STEP_STATE_REPO_AVE/PM5, ELIGIBILITY_PROVIDER, LOGGER, TRACER
          step.interface.ts                    # Step<T>, StepKey, StepPreview
          flow.interface.ts                    # EnrollmentFlow, FlowType
          service.interface.ts                 # IEnrollmentService, InitInput, SubmitStepInput, GetPreviewInput
          repositories.interface.ts            # OrchestratorRepository, StepStateRepository, EligibilityProvider
          observability.interface.ts           # Logger, Tracer (no-op defaults inline)
          errors.ts                            # StepNotFoundError, InvalidPayloadError, UnknownFlowTypeError, InvalidStepKeyError, InvalidStatusError
        enrollment.module.ts                   # forRoot({ flows }) — dynamic module
        enrollment.service.ts                  # implementa IEnrollmentService
        digital-advisor/
          pi/
            pi-flow.module.ts                  # registra PiFlow no token FLOWS (multi)
            pi.flow.ts                         # implementa EnrollmentFlow; FlowType = 'pi'
            steps/
              financial-profile.step.ts        # FinancialProfileStep
              financial-profile.schema.ts      # Zod schema + type inferido
              keys.ts                          # KeyFinancialProfile
        commun/
          steps/                               # placeholder (vazio nesta iteração)
          noop-observability.ts                # NoopLogger, NoopTracer defaults
      sdks/
        es2/
          es2-sdk.module.ts                    # provê EligibilityProvider via Es2Sdk
          es2.sdk.ts                           # @Injectable() implementa EligibilityProvider
          es2.contracts.ts                     # EvaluateResponse, requests
    bff/
      enrollment.controller.ts                 # HTTP boundary
      dto/
        init.dto.ts                            # zod-validated body
        submit-step.dto.ts
      filters/
        enrollment-exception.filter.ts         # mapeia kernel errors → HTTP status
      middleware/
        request-context.middleware.ts          # popula CLS com enrollmentId/userId
    infrastructure/
      in-memory/                               # adapters de teste/local
        in-memory-orchestrator.repository.ts
        in-memory-step-state.repository.ts
  test/
    enrollment.e2e-spec.ts                     # smoke e2e: init → submit → preview
```

## Mudanças principais em relação ao Go

1. **Tokens substituem interfaces na DI.** Toda port ganha um `Symbol` em `contract/tokens.ts`. `@Inject(STEP_STATE_REPO_AVE)` é o equivalente runtime de "passar um `contract.StepStateRepository`".
2. **Registry de flows = per-pack token + factory aggregator.** Nest não tem multi-provider nativo (descoberto na Etapa 3 — `multi: true` não existe na tipagem de `Provider`). Cada `*FlowModule` provê e exporta um token único (`PI_FLOW`) ligado ao flow via `useExisting`. O `EnrollmentModule.forRoot({ flows: [{ module: PiFlowModule, token: PI_FLOW }] })` cria um único provider `FLOWS` via `useFactory: (...flows) => flows` com `inject: [PI_FLOW, ...]`. O `EnrollmentService` recebe `EnrollmentFlow[]` no `@Inject(FLOWS)` e reduz a `Map<FlowType, EnrollmentFlow>` no construtor.
8. **`EnrollmentModule` é `global: true`.** Necessário porque os flow modules (PiFlowModule, etc.) precisam injetar `STEP_STATE_REPO_AVE/PM5`, `ORCHESTRATOR_REPO`, `LOGGER`, `TRACER` — todos provados em `EnrollmentModule.forRoot`. Importar EnrollmentModule de dentro de cada flow module seria circular. Solução: o dynamic module retornado por `forRoot` declara `global: true` e exporta todos os tokens de port, ficando visíveis para qualquer módulo da app (incluindo os flow modules importados por ele mesmo).
3. **`context.Context` → `nestjs-cls` (AsyncLocalStorage).** Middleware seta `enrollmentId`/`userId` por request; adapters injetam `ClsService` em vez de receber por parâmetro. Assinaturas das ports ficam idênticas ao Go (sem IDs vazando).
4. **Validação no kernel via Zod.** `step.validate()` faz `schema.parse(payload)` — em vez do type-assert + branching do Go. O schema vira a única source of truth (`type FinancialProfileDetail = z.infer<typeof Schema>`).
5. **Erros como classes, não sentinels.** `StepNotFoundError extends Error` com `cause` opcional. ExceptionFilter no boundary mapeia cada classe para HTTP status (404/400/409).
6. **No-op observability inline.** `NoopLogger`/`NoopTracer` exportados de `commun/noop-observability.ts` e usados como `useValue` default no `EnrollmentModule.forRoot` quando consumer não passa adapter.
7. **Describe (lib-doc) fica fora desta iteração.** O Go usa reflexão Go; em TS exige `@Step()` decorator + `Reflector` + `DiscoveryService`. Adicionar depois numa iteração dedicada.

## Mapeamento Go → NestJS

| Go (`advice-services/`) | NestJS (`nestjs/src/advice-services/`) |
|---|---|
| `enrollment/contract/enrollment.go` | `enrollment/contract/service.interface.ts` (EnrollmentStatus type) |
| `enrollment/contract/flow.go` | `enrollment/contract/flow.interface.ts` |
| `enrollment/contract/step.go` | `enrollment/contract/step.interface.ts` |
| `enrollment/contract/repositories.go` | `enrollment/contract/repositories.interface.ts` |
| `enrollment/contract/observability.go` | `enrollment/contract/observability.interface.ts` + `commun/noop-observability.ts` |
| `enrollment/commun/errors.go` | `enrollment/contract/errors.ts` |
| `enrollment/contract/service.go` (interface) | `enrollment/contract/service.interface.ts` |
| `enrollment/digital-advisor/service.go` | `enrollment/enrollment.service.ts` + `enrollment.module.ts` |
| `enrollment/digital-advisor/pi/flow.go` | `enrollment/digital-advisor/pi/pi.flow.ts` + `pi-flow.module.ts` |
| `enrollment/digital-advisor/pi/steps/financial-profile.go` | `enrollment/digital-advisor/pi/steps/financial-profile.step.ts` + `.schema.ts` + `keys.ts` |
| `sdks/es2.go` | `sdks/es2/es2.sdk.ts` + `es2-sdk.module.ts` |
| `cmd/` (exemplo de wiring) | `app.module.ts` + `bff/enrollment.controller.ts` |
| — (novo) | `infrastructure/in-memory/*` (adapters de teste) |

## Implementação por etapas (incremental, uma sessão por etapa)

Cada etapa fecha em si: compila + ponto de teste claro. Em caso de retomada futura, basta abrir este plano e pegar a próxima etapa marcada como pendente. **Cada etapa lista os arquivos exatos a criar e o critério de "pronto" verificável.**

### Etapa 0 — Bootstrap do projeto (~6 arquivos)
**Objetivo:** projeto NestJS vazio com deps e tsconfig prontos.
**Arquivos:**
- `nestjs/package.json` — deps: `@nestjs/common`, `@nestjs/core`, `@nestjs/platform-express`, `@nestjs/axios`, `axios`, `zod`, `nestjs-cls`, `rxjs`, `reflect-metadata`. Dev: `typescript`, `@types/node`, `ts-node`, `jest`, `@nestjs/testing`, `supertest`.
- `nestjs/tsconfig.json` — strict, `experimentalDecorators`, `emitDecoratorMetadata`, paths `@advice-services/*` e `@bff/*`.
- `nestjs/nest-cli.json`
- `nestjs/src/main.ts` — stub `NestFactory.create(AppModule)`.
- `nestjs/src/app.module.ts` — stub vazio.
- `nestjs/.gitignore` (`node_modules`, `dist`)

**Pronto quando:** `cd nestjs && npm install && npx tsc --noEmit` passa.

### Etapa 1 — Kernel `contract/` (~7 arquivos)
**Objetivo:** espelhar `advice-services/enrollment/contract/` em TS. Pure types, sem decorators.
**Arquivos:**
- `contract/tokens.ts` — 7 symbols (FLOWS, ORCHESTRATOR_REPO, STEP_STATE_REPO_AVE, STEP_STATE_REPO_PM5, ELIGIBILITY_PROVIDER, LOGGER, TRACER).
- `contract/errors.ts` — 5 classes (StepNotFoundError, InvalidPayloadError, UnknownFlowTypeError, InvalidStepKeyError, InvalidStatusError) com `cause?`.
- `contract/step.interface.ts` — `StepKey` branded string, `StepPreview<T>`, `Step<TIn>` interface, `parseStepKey()`.
- `contract/flow.interface.ts` — `FlowType` branded string, `EnrollmentFlow` interface com `type: FlowType`.
- `contract/service.interface.ts` — `IEnrollmentService`, `InitInput`, `SubmitStepInput`, `GetPreviewInput`, `EnrollmentStatus`.
- `contract/repositories.interface.ts` — `OrchestratorRepository`, `StepStateRepository`, `EligibilityProvider`, `Eligibility`.
- `contract/observability.interface.ts` — `Logger` (info/error/warn/debug), `Tracer` (startSpan), `Span`.
- `commun/noop-observability.ts` — `NoopLogger`, `NoopTracer` exportados como `const`.

**Pronto quando:** `npx tsc --noEmit` passa; nenhum import de `@nestjs/*` em `contract/`.

### Etapa 2 — Facade `EnrollmentService` + `EnrollmentModule.forRoot` (~2 arquivos)
**Objetivo:** equivalente de `digital-advisor/service.go`. Sem packs registrados ainda.
**Arquivos:**
- `enrollment/enrollment.service.ts` — `@Injectable() EnrollmentService implements IEnrollmentService`. Construtor recebe `@Inject(FLOWS) flows: EnrollmentFlow[]`, `@Inject(ORCHESTRATOR_REPO) orchestrator`, `@Inject(LOGGER) logger`, `@Inject(TRACER) tracer`. Constrói `Map<FlowType, EnrollmentFlow>` no construtor. Métodos: `init`, `submitStep`, `getStatus`, `finish`, `getPreview`, `resolveFlow` (privado).
- `enrollment/enrollment.module.ts` — `@Module({})` com `static forRoot(opts: { flows: Type<any>[]; orchestrator: Provider; eligibility?: Provider; logger?: Provider; tracer?: Provider; stepStateAve: Provider; stepStatePm5: Provider }): DynamicModule`. Importa `opts.flows`, registra providers de port com defaults no-op para observability, exporta `EnrollmentService`.

**Pronto quando:** `npx tsc --noEmit` passa. Não há ainda flow concreto — facade compila isoladamente.

### Etapa 3 — Pack PI: flow + step + schema (~5 arquivos)
**Objetivo:** primeiro consumidor concreto. Espelha `digital-advisor/pi/`.
**Arquivos:**
- `digital-advisor/pi/steps/keys.ts` — `export const KeyFinancialProfile = 'financial_profile' as StepKey`.
- `digital-advisor/pi/steps/financial-profile.schema.ts` — Zod schema + `type FinancialProfileDetail = z.infer<...>`. Campos: name, lastName, birthday, retirementAge, taxRegion, partnerOption, partner* opcionais.
- `digital-advisor/pi/steps/financial-profile.step.ts` — `@Injectable() FinancialProfileStep implements Step<FinancialProfileDetail>`. Construtor injeta os 2 STEP_STATE_REPO e LOGGER. `validate` faz `schema.parse(payload)` (lança InvalidPayloadError no catch). `submit` salva no AVE e, se `partnerOption`, também no PM5. `preview` lê do AVE.
- `digital-advisor/pi/pi.flow.ts` — `@Injectable() PiFlow implements EnrollmentFlow`. `readonly type = 'pi' as FlowType`. Construtor recebe `FinancialProfileStep` + ORCHESTRATOR_REPO. Mantém `Map<StepKey, Step>` populado no construtor. Métodos delegam.
- `digital-advisor/pi/pi-flow.module.ts` — exporta `const PI_FLOW = Symbol('PI_FLOW')`; `@Module({ providers: [FinancialProfileStep, PiFlow, { provide: PI_FLOW, useExisting: PiFlow }], exports: [PI_FLOW] })`.

**Pronto quando:** `npx tsc --noEmit` passa. Import de `PiFlowModule` no `EnrollmentModule.forRoot({ flows: [PiFlowModule] })` em `app.module.ts` compila.

### Etapa 4 — Adapters in-memory + smoke test (~3 arquivos)
**Objetivo:** validar que a lib é composable sem infra externa. Espelha o smoke test que o Go PLAN.md previa.
**Arquivos:**
- `infrastructure/in-memory/in-memory-orchestrator.repository.ts` — `@Injectable()`, mantém `Map<string, FlowType>` indexado pelo `enrollmentId` lido do `ClsService`. Métodos init/finish/getStatus/getFlow.
- `infrastructure/in-memory/in-memory-step-state.repository.ts` — `@Injectable()`, `Map<string, Map<StepKey, unknown>>` por enrollmentId.
- `test/enrollment.spec.ts` — usa `Test.createTestingModule` com `EnrollmentModule.forRoot({ flows: [PiFlowModule], orchestrator: {...}, stepStateAve: {...}, stepStatePm5: {...} })`. Cenários: (a) init + submit + preview happy path; (b) submit com payload inválido → `InvalidPayloadError`; (c) submit em step inexistente → `StepNotFoundError`; (d) init com FlowType desconhecido → `UnknownFlowTypeError`.

**Pronto quando:** `npm test` passa nos 4 cenários.

### Etapa 5 — SDK ES2 (adapter HTTP) (~3 arquivos)
**Objetivo:** adapter real que implementa `EligibilityProvider`. Espelha `sdks/es2.go`.
**Arquivos:**
- `sdks/es2/es2.contracts.ts` — types da resposta (EvaluateResponse com Client/Account/Plan stubs como em Go).
- `sdks/es2/es2.sdk.ts` — `@Injectable() Es2Sdk implements EligibilityProvider`. Construtor injeta `HttpService` + config (URL via `@Inject('ES2_CONFIG')`). Método `check(): Promise<Eligibility>` faz GET, parse, mapeia para `Eligibility` do kernel.
- `sdks/es2/es2-sdk.module.ts` — `@Module({ imports: [HttpModule.register({ timeout: 1000 })], providers: [Es2Sdk, { provide: ELIGIBILITY_PROVIDER, useExisting: Es2Sdk }, { provide: 'ES2_CONFIG', useValue: { evaluateUrl: process.env.ES2_EVALUATE_URL } }], exports: [ELIGIBILITY_PROVIDER] })`.

**Pronto quando:** `npx tsc --noEmit` passa; mocking de `HttpService` em teste unitário de `Es2Sdk` cobre 200 e erro de rede.

### Etapa 6 — BFF: controller + filter + middleware + AppModule (~6 arquivos)
**Objetivo:** boundary HTTP usável. `main.ts` sobe e `curl` funciona end-to-end (com in-memory adapters).
**Arquivos:**
- `bff/dto/init.dto.ts` — Zod schema para body de POST /enrollment (`{ flowType: string }`).
- `bff/dto/submit-step.dto.ts` — `{ stepKey: string, payload: unknown }`.
- `bff/middleware/request-context.middleware.ts` — `NestMiddleware`, lê header `x-enrollment-id` e `x-user-id` (ou JWT em prod), seta no `ClsService`.
- `bff/filters/enrollment-exception.filter.ts` — `@Catch()` ExceptionFilter mapeando: `InvalidPayloadError`→400, `StepNotFoundError`→404, `UnknownFlowTypeError`→404, `InvalidStatusError`→409, demais→500.
- `bff/enrollment.controller.ts` — `@Controller('enrollment')`. Rotas: POST `/` (init), POST `/steps/:stepKey` (submit), GET `/status` (getStatus), GET `/steps/:stepKey/preview` (getPreview), POST `/finish`. Cada handler chama `EnrollmentService`.
- `app.module.ts` (substituir stub) — importa `ClsModule.forRoot({ middleware: { mount: true } })`, `Es2SdkModule`, `EnrollmentModule.forRoot({ flows: [PiFlowModule], orchestrator: { provide: ORCHESTRATOR_REPO, useClass: InMemoryOrchestratorRepository }, stepStateAve: { provide: STEP_STATE_REPO_AVE, useClass: InMemoryStepStateRepository }, stepStatePm5: { provide: STEP_STATE_REPO_PM5, useClass: InMemoryStepStateRepository } })`. Registra controller, middleware, filter global.
- `main.ts` (atualizar) — `app.useGlobalFilters(new EnrollmentExceptionFilter())`, `app.listen(3000)`.
- `test/enrollment.e2e-spec.ts` — supertest: POST init → POST submit → GET preview retorna 200 com payload.

**Pronto quando:** `npm run start` sobe; e2e passa; `curl` manual confirmado.

### Etapa 7 — Limpeza, README, e check final
**Objetivo:** projeto entregue.
- README curto em `nestjs/README.md`: como rodar, como adicionar novo flow pack, como trocar adapters in-memory por reais.
- Rodar `npx tsc --noEmit`, `npm test`, `npm run start` — todos verdes.
- Commit final descreve etapas concluídas.

## Arquivos críticos (resumo para retomada rápida)

**Criar (em ordem por etapa):**
1. Etapa 0: `package.json`, `tsconfig.json`, `nest-cli.json`, `main.ts` (stub), `app.module.ts` (stub), `.gitignore`
2. Etapa 1: `contract/{tokens,errors,step.interface,flow.interface,service.interface,repositories.interface,observability.interface}.ts`, `commun/noop-observability.ts`
3. Etapa 2: `enrollment.service.ts`, `enrollment.module.ts`
4. Etapa 3: `pi/steps/{keys,financial-profile.schema,financial-profile.step}.ts`, `pi/{pi.flow,pi-flow.module}.ts`
5. Etapa 4: `infrastructure/in-memory/{in-memory-orchestrator,in-memory-step-state}.repository.ts`, `test/enrollment.spec.ts`
6. Etapa 5: `sdks/es2/{es2.contracts,es2.sdk,es2-sdk.module}.ts`
7. Etapa 6: `bff/dto/{init,submit-step}.dto.ts`, `bff/middleware/request-context.middleware.ts`, `bff/filters/enrollment-exception.filter.ts`, `bff/enrollment.controller.ts`, `app.module.ts` (substituir), `main.ts` (atualizar), `test/enrollment.e2e-spec.ts`
8. Etapa 7: `README.md`

**Reaproveitar do Go (copiar lógica, não código):**
- Estrutura de `Enrollment.Status` e transições (`contract/enrollment.go`).
- Assinatura de `EnrollmentFlow` e `Step`.
- Bodies de `Service.init/submitStep/getStatus/finish/getPreview` (`digital-advisor/service.go`).
- `PiFlow` construção da step map e delegação.
- `FinancialProfile` Validate/Submit/Preview com partner branching.
- Erros sentinela em `enrollment/commun/errors.go`.

## Verificação final

1. `cd nestjs && npx tsc --noEmit` — zero erros.
2. `npm test` — unit + integration todos verdes.
3. `npm run test:e2e` — POST init → POST submit → GET preview returns 200.
4. `npm run start` + `curl` manual confirma boundary.
5. Importar `PiFlowModule` num módulo de exemplo prova que um BFF futuro consegue compor a lib sem tocar no kernel.

## Fora do escopo desta iteração

- Pack `vws/` e `personal-advisor/` (entrar quando tiver código fonte).
- Pack `offers/` (próxima iteração).
- Adapters reais de persistência (Postgres, Redis) — BFF concreto cuida.
- Adapter OTel real para `Tracer`/`Logger` (defaults no-op cobrem dev).
- Describe / lib-doc endpoint (precisa decorator `@Step()` + `DiscoveryService`; iteração dedicada).
- Steps em `commun/steps/` (criar quando aparecer primeiro caso compartilhado).
- Autenticação real (middleware lê headers; JWT entra depois).
- CI / lint / formatter — adicionar quando projeto for promovido.

## Notas operacionais para janelas futuras

- **Como retomar:** abrir este arquivo, achar primeira etapa não-concluída (último critério de "pronto" falhando), executar essa etapa inteira numa sessão.
- **Tamanho de etapa:** todas calibradas para 3-7 arquivos novos pequenos. Se uma etapa estiver crescendo além disso na execução, partir em duas (ex: Etapa 6 pode virar 6a [controller+dto] e 6b [filter+middleware+app.module]).
- **Não misturar etapas:** terminar uma com critério de "pronto" verde antes de tocar na próxima — facilita continuar em outra sessão sem reler tudo.
- **Não criar `nestjs/` agora:** o usuário pode querer revisar o plano antes. A primeira sessão de execução começa pela Etapa 0.
