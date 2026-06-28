import { NestFactory } from '@nestjs/core';

import { AppModule } from './app.module';
import { EnrollmentExceptionFilter } from './bff/filters/enrollment-exception.filter';

async function bootstrap(): Promise<void> {
  const app = await NestFactory.create(AppModule);
  app.useGlobalFilters(new EnrollmentExceptionFilter());
  await app.listen(3000);
}

void bootstrap();
