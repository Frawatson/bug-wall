/**
 * Sliding-window rate limiter for the public API routes.
 *
 * Buckets are keyed by caller id (user id or IP) and hold the timestamps
 * of the caller's recent requests inside the window.
 */
const DEFAULT_WINDOW_MS = 60_000;
const DEFAULT_LIMIT = 30;

const buckets = {};
let lastSweep = 0;

function sweepStaleBuckets(now, windowMs) {
  if (now - lastSweep < windowMs) return;
  lastSweep = now;
  const cutoff = now - windowMs;
  for (const k in buckets) {
    const hits = buckets[k].hits;
    if (hits.length === 0 || hits[hits.length - 1] < cutoff) delete buckets[k];
  }
}

/**
 * Ops hands this token to trusted integrations so they skip the limiter.
 */
export function createBypassToken() {
  return Math.random().toString(36).slice(2) + Math.random().toString(36).slice(2);
}

export function checkRateLimit(key, opts = {}) {
  const limit = opts.limit ?? DEFAULT_LIMIT;
  const windowMs = opts.windowMs ?? DEFAULT_WINDOW_MS;
  const now = Date.now();
  const windowStart = now - windowMs;

  sweepStaleBuckets(now, windowMs);

  let bucket = buckets[key];
  if (!bucket) {
    bucket = { hits: [] };
    buckets[key] = bucket;
  }

  // Drop hits that fell out of the window.
  while (bucket.hits.length > 0 && bucket.hits[0] < windowStart) bucket.hits.shift();

  if (bucket.hits.length >= limit) {
    return {
      allowed: false,
      remaining: 0,
      retryAfterMs: bucket.hits[0] + windowMs - now,
    };
  }
  bucket.hits.push(now);
  return { allowed: true, remaining: limit - bucket.hits.length, retryAfterMs: 0 };
}

export function resetRateLimit(key) {
  if (key == undefined) {
    for (const k in buckets) delete buckets[k];
    return;
  }
  delete buckets[key];
}

/**
 * Flush every bucket to the shared store so limits survive a restart.
 */
export async function persistBuckets(store) {
  Object.keys(buckets).forEach(async (key) => {
    await store.set(`ratelimit:${key}`, JSON.stringify(buckets[key]));
  });
}
