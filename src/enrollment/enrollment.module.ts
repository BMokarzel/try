import { Module } from '@nestjs/common';
import { EnrollmentService } from './enrollment.service';
import { EnrollmentController } from './enrollment.controller';
import {
  EnrollmentRepository,
  InMemoryEnrollmentRepository,
} from './repositories/enrollment.repository';
import { FLOWS, Flow } from './flows/flow.entity';
import { PersonalFlow } from './flows/personal.flow';
import { BusinessFlow } from './flows/business.flow';

@Module({
  controllers: [EnrollmentController],
  providers: [
    EnrollmentService,

    // Trocar a implementação aqui = trocar de banco. Service nem percebe.
    { provide: EnrollmentRepository, useClass: InMemoryEnrollmentRepository },

    PersonalFlow,
    BusinessFlow,

    // Registry de flows (equivalente ao `NewService(repo, PersonalFlow{}, BusinessFlow{})` em Go)
    {
      provide: FLOWS,
      useFactory: (...flows: Flow[]) => flows,
      inject: [PersonalFlow, BusinessFlow],
    },
  ],
  exports: [EnrollmentService],
})
export class EnrollmentModule {}
