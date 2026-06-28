import { Injectable, NestMiddleware } from '@nestjs/common';
import { NextFunction, Request, Response } from 'express';
import { ClsService } from 'nestjs-cls';

/**
 * RequestContextMiddleware populates the request-scoped CLS bag with the
 * identifiers adapters rely on (`enrollmentId`, `userId`). In a real BFF
 * these would come from a JWT or session; here we read headers so smoke
 * tests / curl can drive the flow without an auth layer.
 *
 * Mirrors the role of `context.Context` in the Go lib: the kernel never
 * sees the IDs, but every adapter can pull them from CLS.
 */
@Injectable()
export class RequestContextMiddleware implements NestMiddleware {
  constructor(private readonly cls: ClsService) {}

  use(req: Request, _res: Response, next: NextFunction): void {
    this.cls.run(() => {
      const enrollmentId = req.header('x-enrollment-id');
      const userId = req.header('x-user-id');
      if (enrollmentId) {
        this.cls.set('enrollmentId', enrollmentId);
      }
      if (userId) {
        this.cls.set('userId', userId);
      }
      next();
    });
  }
}
