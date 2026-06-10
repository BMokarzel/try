import { Body, Controller, Get, Param, Post } from '@nestjs/common';
import { EnrollmentService } from './enrollment.service';
import { StepInput } from './entities/enrollment-step.entity';

@Controller('enrollments')
export class EnrollmentController {
  constructor(private readonly service: EnrollmentService) {}

  @Post(':flowType/start')
  start(@Param('flowType') flowType: string) {
    return this.service.start(flowType);
  }

  @Post(':id/steps')
  submit(@Param('id') id: string, @Body() input: StepInput) {
    return this.service.submitStep(id, input);
  }

  @Get(':id')
  status(@Param('id') id: string) {
    return this.service.getStatus(id);
  }
}
