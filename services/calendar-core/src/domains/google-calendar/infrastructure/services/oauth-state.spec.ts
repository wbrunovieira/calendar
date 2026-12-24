import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createOAuthState, verifyOAuthState } from './oauth-state';

const SECRET = 'client-secret';

describe('OAuth state', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-12-24T12:00:00Z'));
  });

  afterEach(() => vi.useRealTimers());

  it('round-trips the calendar id', () => {
    expect(verifyOAuthState(createOAuthState('cal-1', SECRET), SECRET)).toBe('cal-1');
  });

  it('never issues the same state twice', () => {
    expect(createOAuthState('cal-1', SECRET)).not.toBe(createOAuthState('cal-1', SECRET));
  });

  it('rejects a bare calendar id, which is what an attacker could guess', () => {
    expect(verifyOAuthState('cal-1', SECRET)).toBeNull();
  });

  it('rejects a payload swapped under a valid signature', () => {
    const [, signature] = createOAuthState('cal-1', SECRET).split('.');
    const [payload] = createOAuthState('cal-2', SECRET).split('.');
    expect(verifyOAuthState(`${payload}.${signature}`, SECRET)).toBeNull();
  });

  it('rejects a state signed with another secret', () => {
    expect(verifyOAuthState(createOAuthState('cal-1', 'other'), SECRET)).toBeNull();
  });

  it('expires after ten minutes', () => {
    const state = createOAuthState('cal-1', SECRET);
    vi.advanceTimersByTime(10 * 60 * 1000 - 1);
    expect(verifyOAuthState(state, SECRET)).toBe('cal-1');
    vi.advanceTimersByTime(1);
    expect(verifyOAuthState(state, SECRET)).toBeNull();
  });

  it.each([undefined, '', '.', 'a.b.c', ['x', 'y']])('rejects malformed input (%j)', (state) => {
    expect(verifyOAuthState(state, SECRET)).toBeNull();
  });

  it('refuses to sign or verify with a blank secret', () => {
    expect(() => createOAuthState('cal-1', '')).toThrow('GOOGLE_CLIENT_SECRET');
    expect(() => verifyOAuthState('a.b', '')).toThrow('GOOGLE_CLIENT_SECRET');
  });
});
