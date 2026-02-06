import { useState, useCallback } from 'react';
import type { MatcherConfig } from '../types';

interface NewSessionFormProps {
  onCreate: (command: string, matcher: MatcherConfig) => Promise<unknown>;
}

export function NewSessionForm({ onCreate }: NewSessionFormProps) {
  const [command, setCommand] = useState('');
  const [matcherType, setMatcherType] = useState<'simple' | 'boundary'>('simple');
  const [pattern, setPattern] = useState('');
  const [expanded, setExpanded] = useState(false);

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault();
    if (!command.trim()) return;

    const matcher: MatcherConfig = { type: matcherType };
    if (matcherType === 'boundary' && pattern) {
      matcher.pattern = pattern;
    }

    await onCreate(command.trim(), matcher);
    setCommand('');
  }, [command, matcherType, pattern, onCreate]);

  if (!expanded) {
    return (
      <button className="new-session-toggle" onClick={() => setExpanded(true)}>
        + New Session
      </button>
    );
  }

  return (
    <form className="new-session-form" onSubmit={handleSubmit}>
      <input
        type="text"
        value={command}
        onChange={(e) => setCommand(e.target.value)}
        placeholder="Command to run..."
        className="new-session-input"
        autoFocus
      />
      <div className="new-session-matcher">
        <select
          value={matcherType}
          onChange={(e) => setMatcherType(e.target.value as 'simple' | 'boundary')}
          className="new-session-select"
        >
          <option value="simple">Simple (line-by-line)</option>
          <option value="boundary">Boundary (regex)</option>
        </select>
        {matcherType === 'boundary' && (
          <input
            type="text"
            value={pattern}
            onChange={(e) => setPattern(e.target.value)}
            placeholder="Boundary regex..."
            className="new-session-pattern"
          />
        )}
      </div>
      <div className="new-session-actions">
        <button type="submit" className="btn btn-primary" disabled={!command.trim()}>
          Run
        </button>
        <button type="button" className="btn btn-ghost" onClick={() => setExpanded(false)}>
          Cancel
        </button>
      </div>
    </form>
  );
}
