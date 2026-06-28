import { ArgumentsHost, Catch, ExceptionFilter, HttpStatus, Logger } from '@nestjs/common';
import { Response } from 'express';
import { ZodError } from 'zod';

import {
  InvalidPayloadError,
  InvalidStatusError,
  InvalidStepKeyError,
  StepNotFoundError,
  UnknownFlowTypeError,
} from '../../advice-services/enrollment/contract/errors';

/**
 * Maps kernel sentinel errors to HTTP status codes at the boundary. The
 * kernel itself stays transport-agnostic; this filter is the only place
 * that knows about HTTP.
 *
 * Mapping:
 *   - InvalidPayloadError, InvalidStepKeyError, ZodError → 400
 *   - StepNotFoundError, UnknownFlowTypeError → 404
 *   - InvalidStatusError → 409
 *   - everything else → 500
 */
@Catch()
export class EnrollmentExceptionFilter implements ExceptionFilter {
  private readonly logger = new Logger(EnrollmentExceptionFilter.name);

  catch(exception: unknown, host: ArgumentsHost): void {
    const ctx = host.switchToHttp();
    const res = ctx.getResponse<Response>();
    const { status, body } = this.classify(exception);

    if (status >= 500) {
      this.logger.error('unhandled error', exception);
    }
    res.status(status).json(body);
  }

  private classify(exception: unknown): { status: number; body: Record<string, unknown> } {
    if (exception instanceof InvalidPayloadError || exception instanceof InvalidStepKeyError) {
      return { status: HttpStatus.BAD_REQUEST, body: { error: exception.name, message: exception.message } };
    }
    if (exception instanceof ZodError) {
      return {
        status: HttpStatus.BAD_REQUEST,
        body: {
          error: 'ValidationError',
          message: exception.issues.map((i) => i.message).join('; '),
        },
      };
    }
    if (exception instanceof StepNotFoundError || exception instanceof UnknownFlowTypeError) {
      return { status: HttpStatus.NOT_FOUND, body: { error: exception.name, message: exception.message } };
    }
    if (exception instanceof InvalidStatusError) {
      return { status: HttpStatus.CONFLICT, body: { error: exception.name, message: exception.message } };
    }
    const message = exception instanceof Error ? exception.message : 'internal error';
    return {
      status: HttpStatus.INTERNAL_SERVER_ERROR,
      body: { error: 'InternalServerError', message },
    };
  }
}
