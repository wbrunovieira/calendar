import { createHmac, randomBytes, timingSafeEqual } from 'crypto';

const TTL_MS = 10 * 60 * 1000;

interface StatePayload {
  calendarId: string;
  expiresAt: number;
  nonce: string;
}

function sign(payload: string, secret: string): Buffer {
  if (!secret) throw new Error('GOOGLE_CLIENT_SECRET is required to sign the OAuth state');
  return createHmac('sha256', secret).update(`google-oauth-state:${payload}`).digest();
}

/**
 * The OAuth `state`. The callback can't require the API token, because Google sends the browser
 * there directly, so this signature is what proves the flow began at the token-protected
 * `auth/connect`. Without it anyone could attach their own Google account to a calendar.
 */
export function createOAuthState(calendarId: string, secret: string): string {
  const data: StatePayload = {
    calendarId,
    expiresAt: Date.now() + TTL_MS,
    nonce: randomBytes(16).toString('base64url'),
  };
  const payload = Buffer.from(JSON.stringify(data)).toString('base64url');
  return `${payload}.${sign(payload, secret).toString('base64url')}`;
}

/** Returns the calendar id, or null when the state is malformed, forged or expired. */
export function verifyOAuthState(state: unknown, secret: string): string | null {
  // Query parameters can arrive as arrays, whatever the handler's signature says.
  const parts = typeof state === 'string' ? state.split('.') : [];
  if (parts.length !== 2) return null;

  const [payload, signature] = parts;
  const expected = sign(payload, secret);
  const provided = Buffer.from(signature, 'base64url');
  if (provided.length !== expected.length || !timingSafeEqual(provided, expected)) return null;

  const data = JSON.parse(Buffer.from(payload, 'base64url').toString()) as StatePayload;
  return Date.now() < data.expiresAt ? data.calendarId : null;
}
