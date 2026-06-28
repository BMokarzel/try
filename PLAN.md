# Plano: extrair enrollment para uma library multi-BFF

## Context

O commit original (`fa0e9bf`) trazia uma estrutura completa de enrollment em camadas (domínio, application/use cases, flow concreto PI), mas montada como app monolítica dentro de `digital-advisor/`. O objetivo agora é transformar esse desenho numa **library reutilizável por vários BFFs**, mantendo o kernel agnóstico de produto e isolando packs de fluxo (`digital-advisor/pi`, futuramente `vws`, `personal-advisor`).

O usuário já começou o esqueleto local (`advice-services/`) com diretórios e stubs vazios. Este plano define o caminho para preencher esses stubs, portando o código do commit original com os ajustes necessários para virar lib.

**Decisões já tomadas:**
- Use cases ficam **na lib** (eles só dependem de ports — duplicar em cada BFF derrota o propósito).
- Módulo permanece `github.com/BMokarzel/try` por enquanto.
- `commun/steps/` é mantido como slot para steps reutilizáveis entre packs.
- Escopo desta iteração: **só enrollment**. `offers/` fica para depois.

## Árvore-alvo

```
advice-services/
  enrollment/
    contract/                      # kernel da lib (sem nada específico de produto)
      enrollment.go                # Enrollment, Status, transições
      enrollment-flow.go           # FlowType (string), Flow, NewFlow
      enrollment-step.go           # Step, StepKey, StepPayload, StepResult, StepPreview
      repositories.go              # ports: EnrollmentRepository, FlowRepository, StepStateRepository, EligibilityProvider
      error.go                     # sentinels centralizados
      observability.go             # ports Logger/Tracer/Metrics (opcionais)
    application/                   # use cases reutilizáveis (parte da lib)
      commands.go
      init_enrollment.go
      submit_step.go
      finish_enrollment.go
      get_status.go
      get_preview.go
      submit_step_test.go          # teste smoke com fakes in-memory
    commun/
      steps/                       # placeholder para steps compartilhados (vazio por ora)
    digital-advisor/
      pi/
        da-pi-enrollment-flow.go   # NewFlow() *contract.Flow + const FlowType = "pi"
        steps/
          financial-profile.go     # Step concreto
      vws/                         # vazio nesta iteração
    personal-advisor/              # vazio nesta iteração
```

## Mudanças principais em relação ao original

1. **Tirar o enum `FlowType` do kernel.** No original (`digital-advisor/enrollment/enrollment-flow.go`) o `contract` "sabia" sobre `FlowTypePI` e `FlowTypeVWS` via `ParseFlowType`. Numa lib multi-BFF isso vaza domínio para o kernel. Solução: `contract.FlowType` vira apenas `type FlowType string` + `ErrUnknownFlowType`. Cada pack declara sua const (`pi.FlowType contract.FlowType = "pi"`). Parsing de string → FlowType vira responsabilidade do BFF, que conhece os packs que importou.
2. **Centralizar sentinels em `contract/error.go`.** Hoje os erros estão espalhados (`enrollment.go`, `steps.go`, `enrollment-flow.go`). Um único arquivo facilita o consumo pelo BFF (mapear `errors.Is(...)` para HTTP status).
3. **Observability como port opcional.** Use cases podem receber `Logger`, `Tracer`, `Metrics` como campos opcionais (nil = no-op). Não bloqueia adoção e permite ao BFF plugar OTel/zap/etc.
4. **Remover `service/` e `digital-advisor/application/` antigos.** Já estão como deleted no `git status` — confirmar a remoção no commit final.

## Mapeamento original → novo

| Original (commit fa0e9bf) | Novo |
|---|---|
| `digital-advisor/enrollment/enrollment.go` | `advice-services/enrollment/contract/enrollment.go` |
| `digital-advisor/enrollment/enrollment-flow.go` (sem o enum) | `advice-services/enrollment/contract/enrollment-flow.go` |
| `digital-advisor/enrollment/steps.go` | `advice-services/enrollment/contract/enrollment-step.go` |
| `digital-advisor/enrollment/enrollment-repositories.go` | `advice-services/enrollment/contract/repositories.go` |
| sentinels espalhados | `advice-services/enrollment/contract/error.go` |
| — (novo) | `advice-services/enrollment/contract/observability.go` |
| `digital-advisor/application/enrollment/*` | `advice-services/enrollment/application/*` |
| `digital-advisor/advice-services/enrollment/flow/pi/pi.go` | `advice-services/enrollment/digital-advisor/pi/da-pi-enrollment-flow.go` |
| `digital-advisor/advice-services/enrollment/flow/pi/steps/financial-profile.go` | `advice-services/enrollment/digital-advisor/pi/steps/financial-profile.go` |

## Implementação por partes (incremental)

Cada parte é um ciclo curto: implementar → compilar → próxima. Isso preserva contexto entre sessões — basta retomar do próximo bloco pendente.

### Parte 1 — Kernel mínimo (`contract/`)
Preencher os arquivos do kernel. Critério de pronto: `go build ./advice-services/enrollment/contract/...` passa.
- `contract/enrollment.go` — Enrollment, Status, transições
- `contract/enrollment-flow.go` — FlowType (string), Flow, NewFlow (SEM o enum PI/VWS)
- `contract/enrollment-step.go` — Step, StepKey, StepPayload, StepResult, StepPreview
- `contract/repositories.go` — EnrollmentRepository, FlowRepository, StepStateRepository, EligibilityProvider, Eligibility
- `contract/error.go` — sentinels (ErrInvalidStatus, ErrInvalidStepKey, ErrInvalidPayload, ErrStepNotFound, ErrUnknownFlowType)
- `contract/observability.go` — interfaces Logger, Tracer, Metrics (mínimas, opcionais)

### Parte 2 — Use cases (`application/`)
Portar os 5 use cases do commit original, ajustando imports para `contract`. Critério de pronto: `go build ./advice-services/enrollment/application/...` passa.
- `application/commands.go` — 5 commands
- `application/init_enrollment.go`
- `application/submit_step.go`
- `application/finish_enrollment.go`
- `application/get_status.go`
- `application/get_preview.go`

### Parte 3 — Pack PI (`digital-advisor/pi/`)
Primeiro consumidor concreto da lib. Valida que o desenho funciona de ponta a ponta. Critério de pronto: `go build ./...` passa.
- `digital-advisor/pi/da-pi-enrollment-flow.go` — const `FlowType` + `NewFlow() *contract.Flow`
- `digital-advisor/pi/steps/financial-profile.go` — step financeiro

### Parte 4 — Smoke test
Garante que a lib é composable sem infra real. Critério de pronto: `go test ./advice-services/enrollment/...` passa.
- `application/submit_step_test.go` com fakes in-memory
- Cenários: happy path + payload inválido

### Parte 5 — Limpeza & commit
- Verificar deletions staged do `digital-advisor/...` antigo
- `git status` limpo, build verde, testes verdes

## Arquivos críticos

**Criar (preenchendo stubs ou novos):**
- `advice-services/enrollment/contract/enrollment.go`
- `advice-services/enrollment/contract/enrollment-flow.go`
- `advice-services/enrollment/contract/enrollment-step.go`
- `advice-services/enrollment/contract/repositories.go`
- `advice-services/enrollment/contract/error.go`
- `advice-services/enrollment/contract/observability.go`
- `advice-services/enrollment/application/commands.go`
- `advice-services/enrollment/application/init_enrollment.go`
- `advice-services/enrollment/application/submit_step.go`
- `advice-services/enrollment/application/finish_enrollment.go`
- `advice-services/enrollment/application/get_status.go`
- `advice-services/enrollment/application/get_preview.go`
- `advice-services/enrollment/application/submit_step_test.go`
- `advice-services/enrollment/digital-advisor/pi/da-pi-enrollment-flow.go`
- `advice-services/enrollment/digital-advisor/pi/steps/financial-profile.go`

**Reutilizar (copiar/adaptar do commit `fa0e9bf`):**
- Lógica de `Enrollment.Start/Finish` e transições de status
- `Flow.Step / Keys` e `NewFlow(...)`
- Assinatura completa da interface `Step`
- Corpo dos 5 use cases (só trocar import path)
- Step `financial_profile` (Validate/Submit/Preview)

## Verificação

1. `go build ./...` na raiz — compila sem erros.
2. `go test ./advice-services/enrollment/...` — o smoke test de `submit_step_test.go` passa nos dois cenários (feliz + payload inválido).
3. Inspeção manual: importar `advice-services/enrollment/digital-advisor/pi` num arquivo de exemplo (ou no próprio test) e construir `application.SubmitStepUseCase` a partir dos fakes — valida que um BFF futuro consegue compor a lib sem tocar no kernel.
4. `git status` final mostra: arquivos deletados do `digital-advisor/...` antigo confirmados como removidos; novos arquivos sob `advice-services/...` adicionados.

## Fora do escopo desta iteração

- Pack `offers/` (próxima iteração).
- Packs `vws/` e `personal-advisor/` ficam sem código (não estavam no commit original).
- Adapters concretos (Postgres, Redis, HTTP handlers) — responsabilidade do BFF consumidor.
- Renomear o módulo Go.
- Steps em `commun/steps/` — entrar quando aparecer o primeiro caso compartilhado real.
