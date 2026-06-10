import { EnrollmentStep, StepInput } from './enrollment-step.entity';
import { OrchestratorEngine, Orchestrator } from './orchestrator.entity';
import { Flow } from '../flows/flow.entity';
import { EnrollmentRepository } from '../repositories/enrollment.repository';

// Mesmo papel do `EnrollmentInterface` no Go skeleton:
// combina o comportamento de Step (validate/submit) com o de OrchestratorEngine.
export abstract class EnrollmentBase extends EnrollmentStep {
  abstract getSteps(): EnrollmentStep[];
  abstract current(): EnrollmentStep;
  abstract advance(): void;
  abstract init(): void;
  abstract finish(): void;
  abstract get cursor(): number;
  abstract get done(): boolean;
  abstract get flowType(): string;
}

export class Enrollment extends EnrollmentBase {
  private readonly _flowType: string;
  private readonly engine: OrchestratorEngine;

  constructor(
    flow: Flow,
    repo: EnrollmentRepository,
    cursor = 0,
    done = false,
  ) {
    super();
    this._flowType = flow.type;
    this.engine = new Orchestrator(flow.steps(repo), cursor, done);
  }

  get flowType(): string { return this._flowType; }
  get cursor(): number   { return this.engine.cursor; }
  get done(): boolean    { return this.engine.done; }

  async validate(input: StepInput): Promise<void> {
    await this.engine.current().validate(input);
  }

  async submit(): Promise<void> {
    await this.engine.current().submit();
  }

  getSteps(): EnrollmentStep[] { return this.engine.getSteps(); }
  current(): EnrollmentStep    { return this.engine.current(); }
  advance(): void              { this.engine.advance(); }
  init(): void                 { this.engine.init(); }
  finish(): void               { this.engine.finish(); }
}
