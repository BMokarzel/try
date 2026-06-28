  # advice-services (NestJS port)

NestJS port of the Go `advice-services` enrollment library. Same ports & adapters layout, same per-product flow packs, same kernel-agnostic facade — translated into idiomatic Nest (DI tokens, dynamic modules, CLS for request scoping).

See `../NESTJS-PLAN.md` for the design rationale and the staged implementation history.

## Layout

```
src/
  advice-services/
    enrollment/
      contract/                # pure TS interfaces + tokens (zero Nest imports)
      commun/                  # no-op observability defaults
      digital-advisor/pi/      # PI flow pack
      enrollment.module.ts     # forRoot — composition root
      enrollment.service.ts    # product-agnostic facade
    sdks/es2/                  # ES2 eligibility adapter
  infrastructure/in-memory/    # in-memory ports for dev/tests
  bff/                         # HTTP boundary (controller, filter, middleware, DTOs)
  app.module.ts, main.ts
test/                          # e2e
```

## Run

```bash
npm install
npm run start         # http://localhost:3000
npm test              # unit + integration (7 tests)
npm run test:e2e      # HTTP e2e (3 tests)
npm run typecheck     # tsc --noEmit
```

## Smoke via curl

```bash
H='-H x-enrollment-id:enr-1'

curl -X POST $H -H 'content-type: application/json' \
  -d '{"flowType":"pi"}' http://localhost:3000/enrollment

curl -X POST $H -H 'content-type: application/json' \
  -d '{"payload":{"name":"Alice","lastName":"Doe","birthday":"1990-04-12"}}' \
  http://localhost:3000/enrollment/steps/financial_profile

curl $H http://localhost:3000/enrollment/steps/financial_profile/preview
```

## Adding a new flow pack

1. Create `src/advice-services/enrollment/digital-advisor/<pack>/`.
2. Implement `<Pack>Flow implements EnrollmentFlow` with a `readonly type: FlowType`.
3. Implement each step as `Step<Detail>` with a Zod schema for the payload.
4. Create `<pack>-flow.module.ts` exporting `const <PACK>_FLOW = Symbol(...)` and providing the flow under that token.
5. Register in `AppModule`'s `EnrollmentModule.forRoot({ flows: [..., { module: <Pack>FlowModule, token: <PACK>_FLOW }] })`.

No facade changes needed — the registry is built from the `flows` list.

## Swapping the in-memory adapters

`AppModule` uses `InMemoryOrchestratorRepository` and `InMemoryStepStateRepository`. To replace them with real ones, change the `useClass` for each port provider in `EnrollmentModule.forRoot(...)`. The port interfaces (`OrchestratorRepository`, `StepStateRepository`) are stable — adapters just need to satisfy them.

For the real ES2 eligibility adapter, import `Es2SdkModule.forRoot({ config: { useValue: { evaluateUrl: '...' } } })` and remove the inline `eligibility` provider from `EnrollmentModule.forRoot` — the SDK module will provide `ELIGIBILITY_PROVIDER`.

## Design decisions

Captured in `../NESTJS-PLAN.md`:

- Per-pack token + factory aggregator for the flow registry (Nest has no multi-provider primitive).
- `EnrollmentModule.forRoot` returns a `global: true` dynamic module so the port tokens it registers are visible inside the imported flow modules without a circular dependency.
- `nestjs-cls` carries request-scoped identifiers (enrollmentId, userId). Kernel never sees them; adapters pull from CLS.
- Zod schema is the single source of truth for payload shape + runtime validation.
- Kernel errors are classes; the `EnrollmentExceptionFilter` is the only place that knows about HTTP status codes.
