import { INestApplication } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import request from 'supertest';

import { AppModule } from '../src/app.module';
import { EnrollmentExceptionFilter } from '../src/bff/filters/enrollment-exception.filter';

/**
 * End-to-end test exercising the full HTTP boundary:
 *   POST /enrollment           → init
 *   POST /enrollment/steps/:k  → submitStep (zod validation included)
 *   GET  /enrollment/steps/:k/preview → preview
 *
 * The `x-enrollment-id` header is what `RequestContextMiddleware` reads
 * to populate CLS, mimicking the role a JWT/session would play in
 * production.
 */
describe('Enrollment HTTP (e2e)', () => {
  let app: INestApplication;

  beforeAll(async () => {
    const moduleRef = await Test.createTestingModule({ imports: [AppModule] }).compile();
    app = moduleRef.createNestApplication();
    app.useGlobalFilters(new EnrollmentExceptionFilter());
    await app.init();
  });

  afterAll(async () => {
    await app.close();
  });

  const enrollmentId = 'enr-e2e-1';

  it('runs init → submit → preview happy path', async () => {
    const server = app.getHttpServer();

    await request(server)
      .post('/enrollment')
      .set('x-enrollment-id', enrollmentId)
      .send({ flowType: 'pi' })
      .expect(201)
      .expect({ ok: true });

    await request(server)
      .post('/enrollment/steps/financial_profile')
      .set('x-enrollment-id', enrollmentId)
      .send({ payload: { name: 'Alice', lastName: 'Doe', birthday: '1990-04-12' } })
      .expect(201)
      .expect({ ok: true });

    const preview = await request(server)
      .get('/enrollment/steps/financial_profile/preview')
      .set('x-enrollment-id', enrollmentId)
      .expect(200);

    expect(preview.body).toMatchObject({
      data: { name: 'Alice', lastName: 'Doe', birthday: '1990-04-12' },
    });
  });

  it('returns 400 on invalid payload', async () => {
    const server = app.getHttpServer();
    const id = 'enr-e2e-bad';

    await request(server)
      .post('/enrollment')
      .set('x-enrollment-id', id)
      .send({ flowType: 'pi' })
      .expect(201);

    await request(server)
      .post('/enrollment/steps/financial_profile')
      .set('x-enrollment-id', id)
      .send({ payload: { name: '', lastName: 'Doe', birthday: '' } })
      .expect(400);
  });

  it('returns 404 on unknown step key', async () => {
    const server = app.getHttpServer();
    const id = 'enr-e2e-404';

    await request(server)
      .post('/enrollment')
      .set('x-enrollment-id', id)
      .send({ flowType: 'pi' })
      .expect(201);

    await request(server)
      .post('/enrollment/steps/does_not_exist')
      .set('x-enrollment-id', id)
      .send({ payload: {} })
      .expect(404);
  });
});
