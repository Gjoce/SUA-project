import { useEffect, useState } from 'react';
import { errorMessage, SessionError } from './api.js';

export function useData(request, path, pollMs = 0) {
  const [result, setResult] = useState(null);
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    let timer;

    async function load() {
      try {
        const data = await request(path, { signal: controller.signal });
        setResult({ path, data });
      } catch (error) {
        if (error.name !== 'AbortError' && !(error instanceof SessionError)) {
          setResult({ path, error: errorMessage(error) });
        }
      } finally {
        if (pollMs && !controller.signal.aborted) timer = setTimeout(load, pollMs);
      }
    }

    void load();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [request, path, pollMs, revision]);

  const current = result?.path === path ? result : null;
  return {
    data: current?.data,
    error: current?.error,
    reload: () => setRevision((value) => value + 1),
  };
}

export function useAction(report) {
  const [pending, setPending] = useState(false);

  async function run(action) {
    setPending(true);
    try {
      await action();
    } catch (error) {
      report(error);
    } finally {
      setPending(false);
    }
  }

  return { pending, run };
}
