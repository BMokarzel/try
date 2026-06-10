import { Injectable } from '@nestjs/common';
import { randomUUID } from 'crypto';

export interface SessionState {
  flowType: string;
  cursor: number;
  done: boolean;
}

export abstract class EnrollmentRepository {
  // Persistência de dados do passo (chamada por Step.submit()).
  abstract submit(): Promise<void>;

  // Gerenciamento de estado de sessão para o HTTP stateless.
  abstract createSession(flowType: string): Promise<string>;
  abstract loadSession(id: string): Promise<SessionState | null>;
  abstract saveSession(
    id: string,
    cursor: number,
    done: boolean,
  ): Promise<void>;
}

@Injectable()
export class InMemoryEnrollmentRepository extends EnrollmentRepository {
  private readonly sessions = new Map<string, SessionState>();

  async submit(): Promise<void> {
    // stub — em produção persistiria o payload do step
  }

  async createSession(flowType: string): Promise<string> {
    const id = randomUUID();
    this.sessions.set(id, { flowType, cursor: 0, done: false });
    return id;
  }

  async loadSession(id: string): Promise<SessionState | null> {
    return this.sessions.get(id) ?? null;
  }

  async saveSession(
    id: string,
    cursor: number,
    done: boolean,
  ): Promise<void> {
    const existing = this.sessions.get(id);
    if (!existing) return;
    this.sessions.set(id, { ...existing, cursor, done });
  }
}
