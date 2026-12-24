import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { BadRequestException, Logger } from '@nestjs/common';
import { GoogleCalendarController } from './google-calendar.controller';
import { IS_PUBLIC_KEY } from '../../../../common/auth/public.decorator';
import { createOAuthState, verifyOAuthState } from '../services/oauth-state';

const SECRET = 'client-secret';
const FRONTEND = 'https://calendar.example.com/settings/integrations';

describe('GoogleCalendarController OAuth flow', () => {
  const oauth = { getAuthorizationUrl: vi.fn((state: string) => `https://accounts.google.com/?state=${state}`) };
  const connect = { execute: vi.fn() };
  let controller: GoogleCalendarController;

  beforeEach(() => {
    vi.clearAllMocks();
    vi.stubEnv('GOOGLE_CLIENT_SECRET', SECRET);
    vi.stubEnv('GOOGLE_FRONTEND_REDIRECT_URI', FRONTEND);
    controller = new GoogleCalendarController(oauth as any, connect as any, {} as any, {} as any);
  });

  afterEach(() => vi.unstubAllEnvs());

  it('sends Google a signed state for the calendar', () => {
    controller.connect('cal-1');
    expect(verifyOAuthState(oauth.getAuthorizationUrl.mock.calls[0][0], SECRET)).toBe('cal-1');
  });

  it('requires a calendar id to start', () => {
    expect(() => controller.connect('')).toThrow(BadRequestException);
  });

  it('connects the calendar named in the signed state', async () => {
    const result = await controller.callback('code-1', createOAuthState('cal-1', SECRET));
    expect(connect.execute).toHaveBeenCalledWith('code-1', 'cal-1');
    expect(result).toEqual({ url: `${FRONTEND}?connected=true` });
  });

  it('refuses a forged state without touching the calendar', async () => {
    await expect(controller.callback('code-1', 'cal-1')).rejects.toThrow(BadRequestException);
    expect(connect.execute).not.toHaveBeenCalled();
  });

  it('returns to the app when consent is denied and no code arrives', async () => {
    const result = await controller.callback(undefined, createOAuthState('cal-1', SECRET));
    expect(connect.execute).not.toHaveBeenCalled();
    expect(result).toEqual({ url: `${FRONTEND}?connected=false` });
  });

  it('returns to the app when Google rejects the code, without logging it', async () => {
    const logged = vi.spyOn(Logger.prototype, 'error').mockImplementation(() => {});
    connect.execute.mockRejectedValueOnce(new Error('invalid_grant'));
    const result = await controller.callback('code-1', createOAuthState('cal-1', SECRET));
    expect(result).toEqual({ url: `${FRONTEND}?connected=error` });
    expect(logged).toHaveBeenCalledWith(expect.stringContaining('invalid_grant'));
    expect(JSON.stringify(logged.mock.calls)).not.toContain('code-1');
  });

  it('opens only the callback to requests without an API token', () => {
    const proto = GoogleCalendarController.prototype;
    expect(Reflect.getMetadata(IS_PUBLIC_KEY, proto.callback)).toBe(true);
    expect(Reflect.getMetadata(IS_PUBLIC_KEY, GoogleCalendarController)).toBeUndefined();
    for (const handler of [proto.connect, proto.disconnect, proto.pullSync]) {
      expect(Reflect.getMetadata(IS_PUBLIC_KEY, handler)).toBeUndefined();
    }
  });
});
