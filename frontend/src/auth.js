import { expiredToken, invalidToken, send, SessionError } from './api.js';

export const authMode = import.meta.env.VITE_AUTH_MODE || 'jwt';

export function createAuth() {
  if (authMode === 'jwt') return jwtAuth();
  if (authMode === 'auth0') return auth0Auth();
  throw new Error('VITE_AUTH_MODE mora biti jwt ali auth0.');
}

function jwtAuth() {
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
    signOut: clear,
    restore: () => false,
    async signIn(credentials) {
      const data = await send('/auth/login', { method: 'POST', body: credentials });
      if (typeof data.accessToken !== 'string' || !data.accessToken) throw new Error(invalidToken);
      token = data.accessToken;
      return true;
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

function auth0Auth() {
  let clientPromise;
  let signedIn = false;
  const callbackPath = '/auth/callback';
  const origin = window.location.origin;

  function client() {
    const domain = import.meta.env.VITE_AUTH0_DOMAIN;
    const clientId = import.meta.env.VITE_AUTH0_CLIENT_ID;
    const audience = import.meta.env.VITE_AUTH0_AUDIENCE;
    if (!domain || !clientId || !audience) throw new Error('Za prijavo Auth0 manjkajo nastavitve.');

    clientPromise ??= import('@auth0/auth0-spa-js').then(({ Auth0Client }) => new Auth0Client({
      domain,
      clientId,
      authorizationParams: { audience, redirect_uri: `${origin}${callbackPath}` },
      useRefreshTokens: true,
      cacheLocation: 'memory',
    }));
    return clientPromise;
  }

  async function getToken(options) {
    if (!signedIn) return null;
    try {
      return await (await client()).getTokenSilently(options);
    } catch (error) {
      if (['login_required', 'consent_required', 'interaction_required', 'missing_refresh_token', 'invalid_grant'].includes(error.error)) {
        throw new SessionError(expiredToken);
      }
      throw error;
    }
  }

  return {
    getToken: () => getToken(),
    async refreshToken(rejected) {
      const cached = await getToken({ cacheMode: 'cache-only' });
      if (cached && cached !== rejected) return cached;
      return getToken({ cacheMode: 'off' });
    },
    async restore() {
      if (window.location.pathname !== callbackPath) return false;
      try {
        await (await client()).handleRedirectCallback();
        signedIn = true;
        return true;
      } finally {
        window.history.replaceState({}, '', '/');
      }
    },
    async signIn({ register = false }) {
      await (await client()).loginWithRedirect({
        authorizationParams: { screen_hint: register ? 'signup' : 'login' },
      });
      return false;
    },
    async signOut() {
      signedIn = false;
      await (await client()).logout({ logoutParams: { returnTo: origin } });
    },
    async clear() {
      if (!signedIn) return;
      signedIn = false;
      await (await client()).logout({ openUrl: false });
    },
  };
}
