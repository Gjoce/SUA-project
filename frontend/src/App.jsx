import { useCallback, useEffect, useState } from 'react';
import useSession from './useSession.js';
import SignIn from './components/SignIn.jsx';
import Catalog from './components/Catalog.jsx';
import Book from './components/Book.jsx';
import Account from './components/Account.jsx';
import Manage from './components/Manage.jsx';

function getPage() {
  return window.location.hash.slice(1) || 'catalog';
}

export default function App() {
  const [page, setPage] = useState(getPage);
  const [toast, setToast] = useState(null);
  const notify = useCallback((message, type = 'error') => setToast({ message, type }), []);
  const { profile, loading, request, signIn, signOut, report } = useSession(notify);

  useEffect(() => {
    function navigate() {
      setPage(getPage());
      window.scrollTo(0, 0);
    }
    window.addEventListener('hashchange', navigate);
    return () => window.removeEventListener('hashchange', navigate);
  }, []);

  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(null), 6500);
    return () => clearTimeout(timer);
  }, [toast]);

  const bookId = /^book\/([1-9]\d*)$/.exec(page)?.[1];
  const librarian = profile?.role === 'LIBRARIAN';
  const props = { profile, request, report, notify };
  let content;

  if (loading) {
    content = <p role="status">Nalaganje …</p>;
  } else if (bookId) {
    content = <Book key={bookId} id={bookId} {...props} />;
  } else if (profile && page === 'account') {
    content = <Account {...props} />;
  } else if (librarian && page === 'manage') {
    content = <Manage {...props} />;
  } else if (!profile && ['login', 'register', 'account', 'manage'].includes(page)) {
    content = <SignIn key={page} register={page === 'register'} {...{ signIn, report, notify }} />;
  } else {
    content = <Catalog request={request} />;
  }

  return (
    <>
      <header className="site-header">
        <div className="shell header-inner">
          <a className="site-title" href="#catalog">Univerzitetna knjižnica</a>
          {!loading && (
            <nav aria-label="Glavni meni">
              <a href="#catalog" aria-current={page === 'catalog' ? 'page' : undefined}>Katalog</a>
              {profile ? (
                <>
                  <a href="#account" aria-current={page === 'account' ? 'page' : undefined}>Moj račun</a>
                  {librarian && <a href="#manage" aria-current={page === 'manage' ? 'page' : undefined}>Upravljanje</a>}
                  <button className="secondary" onClick={() => signOut().catch(report)}>Odjava</button>
                </>
              ) : (
                <a className="button" href="#login">Prijava</a>
              )}
            </nav>
          )}
        </div>
      </header>

      <main className="shell" key={profile ? profile.id : 'guest'}>{content}</main>

      {toast && (
        <div className={`toast toast-${toast.type}`}>
          <span role={toast.type === 'error' ? 'alert' : 'status'}>{toast.message}</span>
          <button type="button" aria-label="Zapri obvestilo" onClick={() => setToast(null)}>×</button>
        </div>
      )}
    </>
  );
}
