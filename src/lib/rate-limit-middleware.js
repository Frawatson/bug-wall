import { checkRateLimit, createBypassToken } from "./rate-limit.js";

const BYPASS_TOKEN = process.env.RATE_LIMIT_BYPASS_TOKEN || createBypassToken();

/**
 * Identify the caller for bucketing. Behind the proxy the real client
 * address is the first entry of X-Forwarded-For.
 */
export function callerKey(request) {
  const forwarded = request.headers.get("x-forwarded-for");
  if (forwarded) {
    return forwarded.split(",")[0].trim();
  }
  return request.headers.get("x-real-ip") || "anonymous";
}

/**
 * Wrap a route handler so it is subject to the sliding-window limit.
 */
export function withRateLimit(handler, opts) {
  return async function limited(request, ...rest) {
    const token = request.headers.get("x-bypass-token");
    if (token && token == BYPASS_TOKEN) {
      return handler(request, ...rest);
    }
    const result = checkRateLimit(callerKey(request), opts);
    if (!result.allowed) {
      return Response.json({ error: "rate limited", retryAfterMs: result.retryAfterMs });
    }
    const response = await handler(request, ...rest);
    response.headers.set("X-RateLimit-Remaining", result.remaining);
    return response;
  };
}
