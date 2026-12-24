import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { EventEmitter } from 'events';
import type { Request, Response } from 'express';
import { LoggerMiddleware } from './logger.middleware';

describe('LoggerMiddleware', () => {
  let logged: string[];

  beforeEach(() => {
    logged = [];
    vi.spyOn(console, 'log').mockImplementation((...args: unknown[]) => {
      logged.push(args.map(String).join(' '));
    });
  });

  afterEach(() => vi.restoreAllMocks());

  function run(overrides: Record<string, unknown> = {}) {
    const req = {
      method: 'POST',
      originalUrl: '/events?code=oauth-secret&state=signed-state',
      ip: '127.0.0.1',
      headers: {
        authorization: 'Bearer api-secret',
        cookie: 'session=cookie-secret',
        'x-api-key': 'key-secret',
      },
      body: { title: 'private appointment' },
      ...overrides,
    } as unknown as Request;
    const res = Object.assign(new EventEmitter(), { statusCode: 201 });
    const next = vi.fn();
    new LoggerMiddleware().use(req, res as unknown as Response, next);
    res.emit('finish');
    return { next, output: logged.join('\n') };
  }

  it('never logs credentials, headers, query values or the request body', () => {
    const { output } = run();
    for (const secret of [
      'api-secret',
      'cookie-secret',
      'key-secret',
      'oauth-secret',
      'signed-state',
      'private appointment',
    ]) {
      expect(output).not.toContain(secret);
    }
  });

  it('still logs method, path, client IP, status and duration', () => {
    const { output, next } = run();
    expect(output).toContain('POST /events');
    expect(output).toContain('127.0.0.1');
    expect(output).toMatch(/POST \/events 201 - \d+ms/);
    expect(next).toHaveBeenCalledOnce();
  });
});
