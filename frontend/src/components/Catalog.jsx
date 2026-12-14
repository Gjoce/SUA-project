import { useState } from 'react';
import { useData } from '../hooks.js';
import { Content } from './Content.jsx';

export default function Catalog({ request }) {
  const [query, setQuery] = useState('');
  const books = useData(request, query ? `/books?query=${encodeURIComponent(query)}` : '/books');

  function search(event) {
    event.preventDefault();
    const value = new FormData(event.currentTarget).get('query').trim();
    setQuery(value);
  }

  return (
    <>
      <h1>Katalog knjig</h1>
      <form className="search" role="search" onSubmit={search}>
        <label>
          Iskanje po katalogu
          <input name="query" type="search" placeholder="Naslov, avtor ali ISBN" />
        </label>
        <button>Poišči</button>
      </form>

      <Content result={books} empty={query ? 'Za to iskanje ni zadetkov.' : 'V katalogu še ni knjig.'}>
        {(items) => (
          <ul className="book-grid">
            {items.map((book) => (
              <li className="panel" key={book.id}>
                <h2><a href={`#book/${book.id}`}>{book.title}</a></h2>
                <p>{book.author}</p>
                <p className="muted">{[book.genre, book.publishedYear].filter(Boolean).join(' · ')}</p>
              </li>
            ))}
          </ul>
        )}
      </Content>
    </>
  );
}
