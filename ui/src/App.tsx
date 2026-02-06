import { useCallback, useState, useRef, useMemo, useEffect } from 'react';
import { LogViewer } from './components/LogViewer';
import { SearchBar } from './components/SearchBar';
import { SessionList } from './components/SessionList';
import { SessionInfo } from './components/SessionInfo';
import { useLogStream } from './hooks/useLogStream';
import { useLogs } from './hooks/useLogs';
import type { LogEntry } from './types';
import './App.css';

function App() {
  const [selectedSessionId, setSelectedSessionId] = useState<string | null>(null);
  const { sessions, logs, fetchSessions, fetchLogs, killSession, deleteSession, clearLogs } = useLogs();
  const [streamedLogs, setStreamedLogs] = useState<LogEntry[]>([]);
  const [autoScroll, setAutoScroll] = useState(true);
  const [filterLevel, setFilterLevel] = useState<'all' | 'stdout' | 'stderr'>('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [regexError, setRegexError] = useState<string | null>(null);

  const addLogRef = useRef<(entry: LogEntry) => void>(undefined);
  addLogRef.current = (entry: LogEntry) => {
    setStreamedLogs((prev) => [...prev, entry]);
  };

  const handleLog = useCallback((entry: LogEntry) => {
    addLogRef.current?.(entry);
  }, []);

  useEffect(() => {
    if (selectedSessionId) {
      setStreamedLogs([]);
      fetchLogs(selectedSessionId);
    }
  }, [selectedSessionId, fetchLogs]);

  useLogStream(selectedSessionId, handleLog);

  const handleSearch = useCallback((query: string) => {
    setSearchQuery(query);
    setRegexError(null);
  }, []);

  const handleClear = useCallback(() => {
    clearLogs();
    setStreamedLogs([]);
  }, [clearLogs]);

  const handleDelete = useCallback(async (id: string) => {
    await deleteSession(id);
    if (selectedSessionId === id) {
      setSelectedSessionId(null);
      clearLogs();
      setStreamedLogs([]);
    }
  }, [deleteSession, selectedSessionId, clearLogs]);

  const searchRegex = useMemo(() => {
    if (!searchQuery) return null;
    try {
      return new RegExp(searchQuery, 'i');
    } catch {
      setRegexError('Invalid regex');
      return null;
    }
  }, [searchQuery]);

  const allLogs = useMemo(() => [...logs, ...streamedLogs], [logs, streamedLogs]);

  const filteredLogs = useMemo(() => {
    return allLogs.filter((log) => {
      const matchesLevel = filterLevel === 'all' || log.level === filterLevel;
      if (!searchQuery) return matchesLevel;
      if (!searchRegex) return false;
      return matchesLevel && searchRegex.test(log.message);
    });
  }, [allLogs, filterLevel, searchQuery, searchRegex]);

  const selectedSession = useMemo(() => {
    return sessions.find((s) => s.id === selectedSessionId) ?? null;
  }, [sessions, selectedSessionId]);

  return (
    <div className="app">
      <SessionList
        sessions={sessions}
        selectedId={selectedSessionId}
        onSelect={setSelectedSessionId}
        onRefresh={fetchSessions}
        onDelete={handleDelete}
        onKill={killSession}
      />
      <div className="topbar">
        <SessionInfo session={selectedSession} />
        <div className="controls">
          <SearchBar onSearch={handleSearch} error={regexError} />
          <select
            value={filterLevel}
            onChange={(e) => setFilterLevel(e.target.value as typeof filterLevel)}
            className="filter-select"
          >
            <option value="all">All Levels</option>
            <option value="stdout">stdout</option>
            <option value="stderr">stderr</option>
          </select>
          <label className="auto-scroll">
            <input
              type="checkbox"
              checked={autoScroll}
              onChange={(e) => setAutoScroll(e.target.checked)}
            />
            Auto-scroll
          </label>
          <button onClick={handleClear} className="btn btn-ghost">
            Clear
          </button>
        </div>
      </div>
      <main className="main">
        <LogViewer logs={filteredLogs} autoScroll={autoScroll} highlightRegex={searchRegex} />
      </main>
      <footer className="footer">
        {filteredLogs.length} entries
        {allLogs.length !== filteredLogs.length && ` (${allLogs.length} total)`}
      </footer>
    </div>
  );
}

export default App;
