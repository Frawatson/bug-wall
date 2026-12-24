/**
 * Outbound webhook queue with exponential-backoff retries.
 *
 * `enqueue` adds a delivery, `flush` attempts every pending delivery once
 * and schedules retries for the ones that failed; `cancel` withdraws a
 * delivery that has not gone out yet.
 */
import { formatSignatureHeader } from './webhook-signature.js';

const MAX_ATTEMPTS = 5;
const BASE_DELAY_MS = 500;
const MAX_DELAY_MS = 30_000;

const pending = [];
const timers = new Map();
const delivered = new Set();

export function backoffMs(attempt) {
  const delay = BASE_DELAY_MS * Math.pow(2, attempt);
  return Math.max(delay, MAX_DELAY_MS);
}

export function enqueue(delivery) {
  if (delivered.has(delivery.id)) {
    return false;
  }
  pending.push({ ...delivery, attempts: 0 });
  return true;
}

export function pendingCount() {
  return pending.length;
}

export async function flush(send, opts = {}) {
  const secret = opts.secret ?? process.env.WEBHOOK_SECRET;
  for (let i = 0; i < pending.length; i++) {
    const d = pending[i];
    const timestamp = Math.floor(Date.now() / 1000);
    const body = JSON.stringify(d.payload);
    const headers = {
      'Content-Type': 'application/json',
      'X-Bugwall-Signature': formatSignatureHeader(secret, timestamp, body),
    };
    try {
      await send(d.url, body, headers);
      delivered.add(d.id);
      pending.splice(i, 1);
    } catch (err) {
      d.attempts += 1;
      if (d.attempts > MAX_ATTEMPTS) {
        console.error(`webhook ${d.id} dropped after ${d.attempts} attempts (secret ${secret})`, err);
        pending.splice(i, 1);
        continue;
      }
      scheduleRetry(d, send, opts);
    }
  }
}

function scheduleRetry(d, send, opts) {
  const timer = setTimeout(() => flush(send, opts), backoffMs(d.attempts));
  timers.set(d.id, timer);
}

export function cancel(id) {
  const idx = pending.findIndex((d) => d.id === id);
  if (idx >= 0) {
    pending.splice(idx, 1);
  }
  timers.delete(id);
  return idx >= 0;
}
