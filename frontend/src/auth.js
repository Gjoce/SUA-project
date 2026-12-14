import { expiredToken, invalidToken, send, SessionError } from './api.js';

export function createAuth() {
  let token = null;

  function getToken() {
    if (!token) return null;
    // The expiration date is only a UI hint. The API verifies the token and identity.
    const expiresAt = jwtExpiration(token);
    if (expiresAt <= Date.now()) throw new SessionError(expiredToken);
    return token;
  }

  function clear() {
    token = null;
  }

  return {
    getToken,
    clear,
    async signIn(credentials) {
      const data = await send('/auth/login', { method: 'POST', body: credentials });
      if (typeof data.accessToken !== 'string' || !data.accessToken) throw new Error(invalidToken);
      token = data.accessToken;
    },
  };
}

function jwtExpiration(token) {
  try {
    const parts = token.split('.');
    if (parts.length !== 3 || parts.some((part) => !part)) throw new Error();
    const payload = parts[1].replace(/-/g, '+').replace(/_/g, '/');
    const { exp } = JSON.parse(new TextDecoder().decode(Uint8Array.from(atob(payload), (char) => char.charCodeAt(0))));
    if (!Number.isFinite(exp)) throw new Error();
    return exp * 1000;
  } catch {
    throw new SessionError(invalidToken);
  }
}
