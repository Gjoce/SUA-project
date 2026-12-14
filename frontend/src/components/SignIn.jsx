import { authMode } from '../auth.js';
import { useAction } from '../hooks.js';
import { send } from '../api.js';

export default function SignIn({ register, signIn, report, notify }) {
  const { pending, run } = useAction(report);
  const title = register ? 'Registracija' : 'Prijava';

  function submit(event) {
    event.preventDefault();
    const form = event.currentTarget;
    const fields = Object.fromEntries(new FormData(form));

    void run(async () => {
      if (!register) {
        await signIn(fields);
        return;
      }
      await send('/auth/register', { method: 'POST', body: fields });
      form.reset();
      notify('Račun je ustvarjen. Zdaj se lahko prijaviš.', 'success');
      window.location.hash = 'login';
    });
  }

  return (
    <section className="panel auth-panel">
      <h1>{title}</h1>
      {authMode === 'auth0' ? (
        <button disabled={pending} onClick={() => run(() => signIn({ register }))}>
          Nadaljuj z Auth0
        </button>
      ) : (
        <form className="stack" onSubmit={submit}>
          {register && <label>Ime in priimek<input name="name" autoComplete="name" maxLength={100} required /></label>}
          <label>E-pošta<input type="email" name="email" autoComplete="email" required /></label>
          <label>
            Geslo
            <input
              type="password"
              name="password"
              autoComplete={register ? 'new-password' : 'current-password'}
              minLength={register ? 8 : undefined}
              maxLength={register ? 72 : undefined}
              required
            />
          </label>
          <button disabled={pending}>{register ? 'Ustvari račun' : 'Prijavi se'}</button>
        </form>
      )}
      <p className="muted">
        {register ? 'Že imaš račun? ' : 'Potrebuješ račun? '}
        <a href={register ? '#login' : '#register'}>{register ? 'Prijavi se' : 'Registriraj se'}</a>
      </p>
    </section>
  );
}
