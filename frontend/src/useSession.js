import { useCallback, useState } from 'react';
import { createApi, errorMessage, SessionError } from './api.js';
import { createAuth } from './auth.js';

export default function useSession(notify) {
  const [profile, setProfile] = useState(null);
  const [{ auth, api }] = useState(() => {
    const auth = createAuth();
    const api = createApi(auth, (message) => {
      setProfile(null);
      auth.clear();
      notify(message);
    });
    return { auth, api };
  });

  const report = useCallback((error) => {
    if (error.name !== 'AbortError' && !(error instanceof SessionError)) {
      notify(errorMessage(error));
    }
  }, [notify]);

  async function signIn(credentials) {
    try {
      await auth.signIn(credentials);
      api.reset();
      setProfile(await getProfile(api));
      window.location.hash = 'catalog';
    } catch (error) {
      auth.clear();
      if (error.status === 401) throw new Error('E-pošta ali geslo je napačno.');
      if (error.status === 404) throw new Error('Prijavna storitev še ni na voljo.');
      throw error;
    }
  }

  function signOut() {
    api.reset();
    auth.clear();
    setProfile(null);
    window.location.hash = 'catalog';
  }

  return { profile, request: api.request, signIn, signOut, report };
}

async function getProfile(api) {
  const profile = await api.request('/auth/me');
  const validId = Number.isSafeInteger(profile.id) && profile.id > 0;
  const validRole = ['MEMBER', 'LIBRARIAN'].includes(profile.role);
  if (!validId || !validRole || typeof profile.name !== 'string') {
    throw new Error('Storitev ni vrnila veljavnega profila člana.');
  }
  return profile;
}
