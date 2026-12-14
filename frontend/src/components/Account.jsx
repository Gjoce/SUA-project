import { useState } from 'react';
import { useData, useAction } from '../hooks.js';
import { Content } from './Content.jsx';

const date = new Intl.DateTimeFormat('sl', { dateStyle: 'medium' });

export default function Account({ request, profile, report, notify }) {
  const [memberId, setMemberId] = useState(profile.id);
  const loans = useData(request, `/loans?memberId=${memberId}`);
  const reservations = useData(request, `/reservations?memberId=${memberId}`);
  const books = useData(request, '/books');
  const { pending, run } = useAction(report);

  function bookLink(bookId) {
    const book = books.data?.find((item) => item.id === bookId);
    return <a href={`#book/${bookId}`}>{book?.title ?? `Knjiga ${bookId}`}</a>;
  }

  function change(path, message, reload) {
    return run(async () => {
      await request(path, { method: 'POST' });
      notify(message, 'success');
      reload();
    });
  }

  return (
    <>
      <h1>Moj račun</h1>
      <p>{profile.name}{profile.email && <> · {profile.email}</>}</p>
      {profile.role === 'LIBRARIAN' && (
        <form className="inline-form" onSubmit={(event) => {
          event.preventDefault();
          setMemberId(Number(new FormData(event.currentTarget).get('memberId')));
        }}>
          <label>ID člana<input name="memberId" type="number" min="1" defaultValue={profile.id} required /></label>
          <button className="secondary">Prikaži zapise</button>
        </form>
      )}
      <section className="panel">
        <h2>Izposoje</h2>
        <Content result={loans} empty="Ni izposoj.">
          {(items) => (
            <ul className="rows">
              {items.map((loan) => (
                <li key={loan.id} className="row">
                  <div>
                    <strong>{bookLink(loan.bookId)}</strong>
                    <p className="muted">{loan.status === 'returned' ? 'Vrnjeno' : `Rok vračila ${date.format(new Date(loan.dueAt))}`}</p>
                  </div>
                  {loan.status === 'active' && (
                    <button className="secondary" disabled={pending} onClick={() => change(`/loans/${loan.id}/return`, 'Izvod je vrnjen.', loans.reload)}>
                      Vrni
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Content>
      </section>

      <section className="panel">
        <h2>Rezervacije</h2>
        <Content result={reservations} empty="Ni rezervacij.">
          {(items) => (
            <ul className="rows">
              {items.map((reservation) => (
                <li key={reservation.id} className="row">
                  <div>
                    <strong>{bookLink(reservation.bookId)}</strong>
                    <p className="muted">{reservation.status === 'active' ? 'Aktivna' : 'Preklicana'}</p>
                  </div>
                  {reservation.status === 'active' && (
                    <button className="secondary" disabled={pending} onClick={() => change(`/reservations/${reservation.id}/cancel`, 'Rezervacija je preklicana.', reservations.reload)}>
                      Prekliči
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Content>
      </section>
    </>
  );
}
