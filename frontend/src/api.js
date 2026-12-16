export class ApiError extends Error {
  constructor(message, status, code, retryAfter) {
    super(message);
    this.status = status;
    this.code = code;
    this.retryAfter = retryAfter;
  }
}

async function request(path, { method = 'GET', json, file, csrf, signal } = {}) {
  const headers = { Accept: 'application/json' };
  if (method !== 'GET') headers['X-AutoEDA-Request'] = '1';
  if (csrf) headers['X-CSRF-Token'] = csrf;
  if (file) headers['Content-Type'] = 'text/csv';
  if (json) headers['Content-Type'] = 'application/json';
  const timeout = AbortSignal.timeout(45_000);
  const requestSignal = signal ? AbortSignal.any([signal, timeout]) : timeout;

  let response;
  try {
    response = await fetch('/api/v1' + path, {
      method,
      headers,
      body: file ?? (json ? JSON.stringify(json) : undefined),
      credentials: 'same-origin',
      cache: 'no-store',
      signal: requestSignal,
    });
  } catch (error) {
    if (signal?.aborted) throw error;
    if (timeout.aborted) throw new ApiError('Сервер не успел ответить. Повторите попытку.');
    throw new ApiError('Нет связи с сервером. Повторите попытку.');
  }

  if (response.status === 204) return null;
  const result = await response.json().catch(() => null);
  if (!response.ok || !result) {
    if (result?.code === 'session_required' && path !== '/auth/session') {
      window.dispatchEvent(new Event('autoeda:session-expired'));
    }
    const retryAfter = Number(response.headers.get('Retry-After'));
    const message = response.status === 413 ? 'Файл превышает лимит загрузки.' : 'Сервис временно недоступен. Повторите попытку.';
    const throttled = response.status === 429 && retryAfter > 0;
    throw new ApiError(throttled ? `Повторите попытку через ${retryAfter} сек.` : result?.message || message,
      response.status, result?.code, retryAfter);

  }
  return result;
}

export const api = {
  session: signal => request('/auth/session', { signal }),
  login: json => request('/auth/login', { method: 'POST', json }),
  register: json => request('/auth/register', { method: 'POST', json }),
  profile: (json, csrf) => request('/profile', { method: 'PATCH', json, csrf }),
  logout: (csrf, all) => request(all ? '/auth/logout-all' : '/auth/logout', { method: 'POST', csrf }),
  analyze: (file, delimiter, csrf, signal) => request('/analysis?' + new URLSearchParams({ view: 'preview', delimiter }), { method: 'POST', file, csrf, signal }),
};
