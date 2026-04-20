export class ApiError extends Error {
  constructor(code, message, status) {
    super(message);
    this.code = code;
    this.status = status;
  }
}

// Global 401 event — AuthContext listens for this to redirect to /login.
export const AUTH_EXPIRED_EVENT = 'bankflow:auth-expired';

export async function apiFetch(path, options = {}) {
  const url = `/api/v1${path}`;

  const config = {
    credentials: 'include', // send session cookie with every request
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  };

  if (options.body && typeof options.body !== 'string') {
    config.body = JSON.stringify(options.body);
  }

  const res = await fetch(url, config);

  if (res.status === 401) {
    window.dispatchEvent(new Event(AUTH_EXPIRED_EVENT));
    const data = await res.json().catch(() => ({}));
    throw new ApiError(data.error || 'UNAUTHORIZED', data.message || 'Session expired.', 401);
  }

  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw new ApiError(
      data.error || 'UNKNOWN_ERROR',
      data.message || 'An unexpected error occurred.',
      res.status,
    );
  }

  // 204 No Content
  if (res.status === 204) return null;

  return res.json();
}
