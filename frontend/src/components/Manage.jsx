import { useData, useAction } from '../hooks.js';
import { Content } from './Content.jsx';

export default function Manage({ request, report, notify }) {
  const books = useData(request, '/books');
  const genres = useData(request, '/genres');
  const members = useData(request, '/members');
  const copies = useData(request, '/copies');

  async function addBook(fields) {
    const body = { title: fields.title.trim(), author: fields.author.trim() };
    if (fields.genreId) body.genreId = Number(fields.genreId);
    await request('/books', { method: 'POST', body });
    books.reload();
  }

  async function addCopy(fields) {
    const body = { bookId: Number(fields.bookId) };
    if (fields.barcode.trim()) body.barcode = fields.barcode.trim();
    await request('/copies', { method: 'POST', body });
    copies.reload();
  }

  async function changeStatus(fields) {
    const member = members.data.find((item) => item.id === Number(fields.memberId));
    const { name, email } = member;
    await request(`/members/${member.id}`, { method: 'PUT', body: { name, email, status: fields.status } });
    members.reload();
  }

  async function changeCopyStatus(fields) {
    const copy = copies.data.find((item) => item.id === Number(fields.copyId));
    await request(`/copies/${copy.id}`, { method: 'PATCH', body: { status: fields.status, expectedStatus: copy.status } });
    copies.reload();
  }

  return (
    <>
      <h1>Upravljanje knjižnice</h1>
      <div className="management-grid">
        <section className="panel">
          <h2>Dodaj knjigo</h2>
          <ManageForm {...{ report, notify }} action={addBook} success="Knjiga je dodana." submitLabel="Dodaj knjigo">
            <label>Naslov<input name="title" maxLength={200} required /></label>
            <label>Avtor<input name="author" maxLength={200} required /></label>
            {!!genres.data?.length && (
              <label>
                Žanr
                <select name="genreId">
                  <option value="">Izberi žanr</option>
                  {genres.data.map((genre) => <option value={genre.id} key={genre.id}>{genre.name}</option>)}
                </select>
              </label>
            )}
          </ManageForm>
        </section>

        <section className="panel">
          <h2>Dodaj izvod</h2>
          <Content result={books} empty="Za dodajanje izvoda najprej dodaj knjigo.">
            {(items) => (
              <ManageForm {...{ report, notify }} action={addCopy} success="Izvod je dodan." submitLabel="Dodaj izvod">
                <label>
                  Knjiga
                  <select name="bookId" required defaultValue="">
                    <option value="" disabled>Izberi knjigo</option>
                    {items.map((book) => <option key={book.id} value={book.id}>{book.title}</option>)}
                  </select>
                </label>
                <label>Črtna koda<input name="barcode" maxLength={50} /></label>
              </ManageForm>
            )}
          </Content>
        </section>

        <section className="panel">
          <h2>Status članstva</h2>
          <Content result={members} empty="Ni članov.">
            {(items) => (
              <ManageForm {...{ report, notify }} action={changeStatus} success="Status članstva je posodobljen." submitLabel="Shrani status">
                <label>
                  Član
                  <select name="memberId" required defaultValue="">
                    <option value="" disabled>Izberi člana</option>
                    {items.map((member) => (
                      <option key={member.id} value={member.id}>{member.name} ({member.email}) · {member.status === 'active' ? 'aktiven' : 'blokiran'}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Status
                  <select name="status" required defaultValue="">
                    <option value="" disabled>Izberi status</option>
                    <option value="active">Aktiven</option>
                    <option value="suspended">Blokiran</option>
                  </select>
                </label>
              </ManageForm>
            )}
          </Content>
        </section>

        <section className="panel">
          <h2>Status izvoda</h2>
          <Content result={copies} empty="Ni izvodov.">
            {(items) => (
              <ManageForm {...{ report, notify }} action={changeCopyStatus} success="Status izvoda je posodobljen." submitLabel="Shrani status">
                <label>
                  Izvod
                  <select name="copyId" required defaultValue="">
                    <option value="" disabled>Izberi izvod</option>
                    {items.filter((copy) => copy.status !== 'on_loan').map((copy) => (
                      <option key={copy.id} value={copy.id}>{copy.barcode || `Izvod ${copy.id}`}</option>
                    ))}
                  </select>
                </label>
                <label>
                  Status
                  <select name="status" required defaultValue="">
                    <option value="" disabled>Izberi status</option>
                    <option value="available">Na voljo</option>
                    <option value="maintenance">V vzdrževanju</option>
                    <option value="lost">Izgubljen</option>
                  </select>
                </label>
              </ManageForm>
            )}
          </Content>
        </section>
      </div>
    </>
  );
}

function ManageForm({ action, success, submitLabel, report, notify, children }) {
  const { pending, run } = useAction(report);

  function submit(event) {
    event.preventDefault();
    const form = event.currentTarget;
    const fields = Object.fromEntries(new FormData(form));
    void run(async () => {
      await action(fields);
      form.reset();
      notify(success, 'success');
    });
  }

  return (
    <form className="stack" onSubmit={submit}>
      {children}
      <button disabled={pending}>{submitLabel}</button>
    </form>
  );
}
