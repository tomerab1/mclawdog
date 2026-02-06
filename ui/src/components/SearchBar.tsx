import { useState, useCallback } from 'react';

interface SearchBarProps {
  onSearch: (query: string) => void;
  placeholder?: string;
  error?: string | null;
}

export function SearchBar({ onSearch, placeholder = 'Regex search...', error }: SearchBarProps) {
  const [query, setQuery] = useState('');

  const handleSubmit = useCallback(
    (e: React.FormEvent) => {
      e.preventDefault();
      onSearch(query);
    },
    [query, onSearch]
  );

  const handleChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    setQuery(e.target.value);
  }, []);

  const handleClear = useCallback(() => {
    setQuery('');
    onSearch('');
  }, [onSearch]);

  return (
    <form className="search-bar" onSubmit={handleSubmit}>
      <input
        type="text"
        value={query}
        onChange={handleChange}
        placeholder={placeholder}
        className={`search-input ${error ? 'search-input-error' : ''}`}
      />
      {error && <span className="search-error">{error}</span>}
      {query && !error && (
        <button type="button" onClick={handleClear} className="search-clear">
          ×
        </button>
      )}
      <button type="submit" className="search-button">
        Search
      </button>
    </form>
  );
}
