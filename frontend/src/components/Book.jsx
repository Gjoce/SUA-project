import { useData, useAction } from '../hooks.js';
import { Content } from './Content.jsx';

export default function Book({ id, profile, request, report, notify }) {
  const book = useData(request, `/books/${id}`);
  const availability = useData(request, `/books/${id}/availability`, 15_000);
  const reviews = useData(request, `/books/${id}/reviews`);
  const returned = useData(request, profile && `/loans?memberId=${profile.id}&bookId=${id}&status=returned`);

  return (
    <>
      <a href="#catalog">← Nazaj v katalog</a>
      <Content result={book}>
        {(item) => (
          <div className="book-heading">
            <h1>{item.title}</h1>
            <p>{item.author}</p>
            <p className="muted">{[item.genre, item.publishedYear, item.isbn && `ISBN ${item.isbn}`].filter(Boolean).join(' · ')}</p>
          </div>
        )}
      </Content>

      <section className="panel">
        <h2>Razpoložljivost</h2>
        <Content result={availability}>
          {(stock) => (
            <>
              <p>Prosti izvodi <strong>{stock.availableCopies} / {stock.totalCopies}</strong></p>
              {profile && book.data && (
                <BorrowForm {...{ profile, request, report, notify, stock }} bookId={book.data.id} reload={availability.reload} />
              )}
              {!profile && <a href="#login">Prijavi se za izposojo ali rezervacijo</a>}
            </>
          )}
        </Content>
      </section>

      <section className="panel">
        <h2>Ocene</h2>
        <Content result={reviews} empty="Knjiga še nima ocen.">
          {(items) => (
            <ul className="rows">
              {items.map((review) => (
                <li key={review.id}>
                  <strong>{review.rating} / 5</strong>
                  {review.comment && <p>{review.comment}</p>}
                </li>
              ))}
            </ul>
          )}
        </Content>
        {returned.data?.length > 0 && book.data && !reviews.data?.some((review) => review.memberId === profile.id) && (
          <ReviewForm {...{ profile, request, report, notify }} bookId={book.data.id} reload={reviews.reload} />
        )}
      </section>
    </>
  );
}

function BorrowForm({ profile, request, report, notify, stock, bookId, reload }) {
  const { pending, run } = useAction(report);
  const canBorrow = stock.availableCopyIds?.length > 0;

  function submit(event) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const body = { memberId: Number(form.get('memberId') ?? profile.id), bookId };
    if (canBorrow) body.copyId = Number(form.get('copyId'));

    void run(async () => {
      try {
        await request(canBorrow ? '/loans' : '/reservations', { method: 'POST', body });
        notify(canBorrow ? 'Izposoja je zabeležena.' : 'Rezervacija je ustvarjena.', 'success');
      } finally {
        reload();
      }
    });
  }

  return (
    <form className="inline-form" onSubmit={submit}>
      {profile.role === 'LIBRARIAN' && (
        <label>ID člana<input name="memberId" type="number" min="1" defaultValue={profile.id} required /></label>
      )}
      {canBorrow && (
        <label>
          Izvod
          <select name="copyId">
            {stock.availableCopyIds.map((id) => <option value={id} key={id}>Izvod {id}</option>)}
          </select>
        </label>
      )}
      <button disabled={pending}>{canBorrow ? 'Izposodi' : 'Rezerviraj'}</button>
    </form>
  );
}

function ReviewForm({ profile, request, report, notify, bookId, reload }) {
  const { pending, run } = useAction(report);

  function submit(event) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const body = { bookId, memberId: profile.id, rating: Number(form.get('rating')), comment: form.get('comment') };
    void run(async () => {
      await request('/reviews', { method: 'POST', body });
      notify('Ocena je objavljena.', 'success');
      reload();
    });
  }

  return (
    <form className="stack review-form" onSubmit={submit}>
      <label>
        Ocena
        <select name="rating" defaultValue="5">
          {[5, 4, 3, 2, 1].map((rating) => <option key={rating}>{rating}</option>)}
        </select>
      </label>
      <label>Komentar<textarea name="comment" rows="3" maxLength={500} /></label>
      <button disabled={pending}>Oddaj oceno</button>
    </form>
  );
}
