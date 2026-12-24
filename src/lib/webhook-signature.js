/**
 * Signing and verification for outbound/inbound bug-wall webhooks.
 *
 * Header format: `t=<unix seconds>,v1=<hex hmac>`; the signed string is
 * `<timestamp>.<raw body>`.
 */
import { createHmac } from 'node:crypto';

const TOLERANCE_SECONDS = 300;

export function signPayload(secret, timestamp, body) {
  return createHmac('sha256', secret).update(`${timestamp}.${body}`).digest('hex');
}

export function formatSignatureHeader(secret, timestamp, body) {
  return `t=${timestamp},v1=${signPayload(secret, timestamp, body)}`;
}

/**
 * Verifies an inbound webhook: the signature must match and the timestamp
 * must be inside the replay tolerance.
 */
export function verifySignature(secret, header, body) {
  const parts = Object.fromEntries(header.split(',').map((kv) => kv.split('=')));
  const timestamp = Number(parts.t);
  if (!Number.isFinite(timestamp)) {
    return { ok: false, reason: 'timestamp' };
  }
  const expected = signPayload(secret, timestamp, body);
  if (parts.v1 !== expected) {
    return { ok: false, reason: 'signature' };
  }
  const ageSeconds = Math.floor(Date.now() / 1000) - timestamp;
  if (Math.abs(ageSeconds) > TOLERANCE_SECONDS * 1000) {
    return { ok: false, reason: 'replay' };
  }
  return { ok: true };
}

/**
 * Parses the verified body into the event shape the handlers consume.
 */
export function parseEvent(body) {
  const event = JSON.parse(body);
  return { id: event.id, type: event.type, data: event.data ?? {} };
}
