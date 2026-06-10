import {
  Injectable,
  Inject,
  NotFoundException,
} from '@nestjs/common';
import { Flow, FLOWS } from './flows/flow.entity';
import { Enrollment } from './entities/enrollment.entity';
import { EnrollmentRepository } from './repositories/enrollment.repository';
import { StepInput } from './entities/enrollment-step.entity';

export interface EnrollmentStatus {
  id: string;
  flowType: string;
  cursor: number;
  done: boolean;
  totalSteps: number;
}

@Injectable()
export class EnrollmentService {
  private readonly flows = new Map<string, Flow>();

  constructor(
    @Inject(FLOWS) flows: Flow[],
    private readonly repo: EnrollmentRepository,
  ) {
    for (const f of flows) this.flows.set(f.type, f);
  }

  async start(flowType: string): Promise<EnrollmentStatus> {
    const flow = this.requireFlow(flowType);
    const id = await this.repo.createSession(flowType);
    const e = new Enrollment(flow, this.repo);
    return this.status(id, e);
  }

  async submitStep(id: string, input: StepInput): Promise<EnrollmentStatus> {
    const e = await this.load(id);

    try {
      await e.validate(input);
    } catch (err) {
      throw new Error(`validate: ${(err as Error).message}`);
    }
    try {
      await e.submit();
    } catch (err) {
      throw new Error(`submit: ${(err as Error).message}`);
    }
    e.advance();

    await this.repo.saveSession(id, e.cursor, e.done);
    return this.status(id, e);
  }

  async getStatus(id: string): Promise<EnrollmentStatus> {
    const e = await this.load(id);
    return this.status(id, e);
  }

  private async load(id: string): Promise<Enrollment> {
    const state = await this.repo.loadSession(id);
    if (!state) throw new NotFoundException(`enrollment not found: ${id}`);
    const flow = this.requireFlow(state.flowType);
    return new Enrollment(flow, this.repo, state.cursor, state.done);
  }

  private requireFlow(type: string): Flow {
    const flow = this.flows.get(type);
    if (!flow) throw new NotFoundException(`unknown flow type: "${type}"`);
    return flow;
  }

  private status(id: string, e: Enrollment): EnrollmentStatus {
    return {
      id,
      flowType: e.flowType,
      cursor: e.cursor,
      done: e.done,
      totalSteps: e.getSteps().length,
    };
  }
}
