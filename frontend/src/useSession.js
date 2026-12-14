import { useCallback, useEffect, useState } from 'react';
import { createApi, errorMessage, SessionError } from './api.js';
import { createAuth } from './auth.js';

export default function useSession(notify) {
  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [{ auth, api }] = useState(() => {
    const auth = createAuth();
    const api = createApi(auth, (message) => {
      setProfile(null);
      void Promise.resolve(auth.clear()).catch(() => {});
      notify(message);
    });
    return { auth, api };
  });

  const report = useCallback((error) => {
    if (error.name !== 'AbortError' && !(error instanceof SessionError)) {
      notify(errorMessage(error));
    }
  }, [notify]);

  useEffect(() => {
    async function restore() {
      try {
        if (await auth.restore()) setProfile(await getProfile(api));
      } catch (error) {
        await auth.clear();
        report(error);
      } finally {
        setLoading(false);
      }
    }

    void restore();
  }, [auth, api, report]);

  async function signIn(credentials) {
    try {
      if (!await auth.signIn(credentials)) return;
      api.reset();
      setProfile(await getProfile(api));
      window.location.hash = 'catalog';
    } catch (error) {
      await auth.clear();
      if (error.status === 401) throw new Error('E-pošta ali geslo je napačno.');
      if (error.status === 404) throw new Error('Prijavna storitev še ni na voljo.');
      throw error;
    }
  }

  async function signOut() {
    api.reset();
    setProfile(null);
    window.location.hash = 'catalog';
    await auth.signOut();
  }

  return { profile, loading, request: api.request, signIn, signOut, report };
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
