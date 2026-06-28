import { Body, Controller, Get, Param, Post } from '@nestjs/common';

import { FlowType } from '../advice-services/enrollment/contract/flow.interface';
import { parseStepKey } from '../advice-services/enrollment/contract/step.interface';
import { EnrollmentService } from '../advice-services/enrollment/enrollment.service';
import { InitDtoSchema } from './dto/init.dto';
import { SubmitStepDtoSchema } from './dto/submit-step.dto';

/**
 * HTTP boundary for the enrollment use cases. Each handler:
 *   1. validates the input with Zod (raw → DTO);
 *   2. converts boundary strings (flowType, stepKey) into branded kernel
 *      types via the `parseStepKey` helper or a plain cast;
 *   3. delegates to `EnrollmentService`;
 *   4. lets exceptions propagate — `EnrollmentExceptionFilter` maps them
 *      to HTTP status codes.
 *
 * Identifiers (enrollmentId, userId) are NOT in the body. They're pulled
 * from CLS, which `RequestContextMiddleware` populates from request
 * headers.
 */
@Controller('enrollment')
export class EnrollmentController {
  constructor(private readonly enrollment: EnrollmentService) {}

  @Post()
  async init(@Body() body: unknown): Promise<{ ok: true }> {
    const dto = InitDtoSchema.parse(body);
    await this.enrollment.init({ flowType: dto.flowType as FlowType });
    return { ok: true };
  }

  @Post('steps/:stepKey')
  async submitStep(@Param('stepKey') rawKey: string, @Body() body: unknown): Promise<{ ok: true }> {
    const { payload } = SubmitStepDtoSchema.parse(body);
    const stepKey = parseStepKey(rawKey);
    await this.enrollment.submitStep({ stepKey, payload });
    return { ok: true };
  }

  @Get('status')
  async getStatus(): Promise<unknown> {
    return this.enrollment.getStatus();
  }

  @Get('steps/:stepKey/preview')
  async getPreview(@Param('stepKey') rawKey: string): Promise<unknown> {
    const stepKey = parseStepKey(rawKey);
    return this.enrollment.getPreview({ stepKey });
  }

  @Post('finish')
  async finish(): Promise<{ ok: true }> {
    await this.enrollment.finish();
    return { ok: true };
  }
}
