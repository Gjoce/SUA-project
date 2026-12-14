export function Content({ result, empty, children }) {
  if (result.error) {
    return (
      <div className="notice">
        <p>{result.error}</p>
        <button type="button" className="secondary" onClick={result.reload}>Poskusi znova</button>
      </div>
    );
  }
  if (result.data === undefined) return <p role="status">Nalaganje …</p>;
  if (Array.isArray(result.data) && result.data.length === 0) return <p className="muted">{empty}</p>;
  return children(result.data);
}
