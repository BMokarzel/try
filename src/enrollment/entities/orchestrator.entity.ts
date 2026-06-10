import { EnrollmentStep } from './enrollment-step.entity';

export abstract class OrchestratorEngine {
  abstract getSteps(): EnrollmentStep[];
  abstract current(): EnrollmentStep;
  abstract advance(): void;
  abstract init(): void;
  abstract finish(): void;
  abstract get cursor(): number;
  abstract get done(): boolean;
}

export class Orchestrator extends OrchestratorEngine {
  private _cursor: number;
  private _done: boolean;

  constructor(
    private readonly steps: EnrollmentStep[],
    cursor = 0,
    done = false,
  ) {
    super();
    this._cursor = cursor;
    this._done = done;
  }

  get cursor(): number { return this._cursor; }
  get done(): boolean  { return this._done; }

  getSteps(): EnrollmentStep[] {
    return this.steps;
  }

  current(): EnrollmentStep {
    if (this._done) throw new Error('enrollment is already finished');
    if (this._cursor >= this.steps.length) throw new Error('no current step');
    return this.steps[this._cursor];
  }

  advance(): void {
    if (this._done) throw new Error('enrollment is already finished');
    if (this._cursor >= this.steps.length - 1) {
      this.finish();
      return;
    }
    this._cursor++;
  }

  init(): void {
    this._cursor = 0;
    this._done = false;
  }

  finish(): void {
    this._done = true;
  }
}
