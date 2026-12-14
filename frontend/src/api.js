export class ApiError extends Error {
  constructor(status, details, challenge) {
    super(details?.message || details?.error_message || details?.error_description || 'Zahteva ni uspela.');
    this.status = status;
    this.code = details?.code || details?.error;
    this.challenge = challenge;
  }
}

export class SessionError extends Error {}

export const invalidToken = 'Prijavni žeton je neveljaven. Prijavi se znova.';
export const expiredToken = 'Prijavna seja je potekla. Prijavi se znova.';

export async function send(path, { method = 'GET', body, signal } = {}, token) {
  const headers = { Accept: 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  const response = await fetch(`/api${path}`, {
    method,
    headers,
    signal,
    body: body === undefined ? undefined : JSON.stringify(body),
    redirect: 'error',
    cache: 'no-store',
  });
  if (response.status === 204) return;

  const data = await response.json().catch(() => null);
  signal?.throwIfAborted();
  if (!response.ok) {
    throw new ApiError(response.status, data, response.headers.get('WWW-Authenticate'));
  }
  if (data === null) throw new Error('Storitev je vrnila nepričakovan odgovor.');
  return data;
}

export function createApi(auth, onSessionError) {
  let session = 0;

  function reset() {
    session += 1;
  }

  async function request(path, options) {
    const activeSession = session;
    function checkSession() {
      options?.signal?.throwIfAborted();
      if (activeSession !== session) throw new DOMException('Session changed', 'AbortError');
    }

    try {
      const token = await auth.getToken();
      checkSession();
      let data;
      try {
        data = await send(path, options, token);
      } catch (error) {
        checkSession();
        if (!token || error.status !== 401) throw error;

        const renewedToken = await auth.refreshToken?.(token);
        checkSession();
        if (!renewedToken) throw rejectedToken(error);

        data = await send(path, options, renewedToken).catch((retryError) => {
          throw retryError.status === 401 ? rejectedToken(retryError) : retryError;
        });
      }
      checkSession();
      return data;
    } catch (error) {
      checkSession();
      if (error instanceof SessionError) {
        reset();
        onSessionError(error.message);
      }
      throw error;
    }
  }

  return { request, reset };
}

function rejectedToken(error) {
  const details = `${error.code} ${error.message} ${error.challenge}`;
  if (/expir|potek/i.test(details)) return new SessionError(expiredToken);
  if (/invalid|neveljav/i.test(details)) return new SessionError(invalidToken);
  return new SessionError('Prijavni žeton je neveljaven ali je potekel. Prijavi se znova.');
}

export function errorMessage(error) {
  if (error.status === 401) return 'Za dostop do teh podatkov se prijavi.';
  if (error.status === 403) return 'Za to dejanje nimaš dovoljenja.';
  if ([502, 503, 504].includes(error.status) || error instanceof TypeError) {
    return 'Storitev trenutno ni dosegljiva. Poskusi znova.';
  }
  if (error.status >= 500) return 'Prišlo je do napake v storitvi. Poskusi znova.';
  return error.message;
}
