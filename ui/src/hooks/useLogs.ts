import { useState, useCallback } from 'react';
import type { LogEntry, Session, MatcherConfig } from '../types';

export function useLogs() {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchSessions = useCallback(async () => {
    try {
      const res = await fetch('/api/v1/sessions');
      if (!res.ok) throw new Error('Failed to fetch sessions');
      const json = await res.json();
      setSessions(json.data || []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    }
  }, []);

  const fetchLogs = useCallback(async (sessionId: string, search?: string) => {
    try {
      setLoading(true);
      const params = new URLSearchParams();
      if (search) params.set('search', search);

      const res = await fetch(`/api/v1/sessions/${sessionId}/logs?${params}`);
      if (!res.ok) throw new Error('Failed to fetch logs');
      const json = await res.json();
      setLogs(json.data || []);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, []);

  const createSession = useCallback(async (command: string, matcher: MatcherConfig) => {
    try {
      const res = await fetch('/api/v1/sessions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ command, matcher }),
      });
      if (!res.ok) throw new Error('Failed to create session');
      const json = await res.json();
      await fetchSessions();
      return json.data as Session;
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
      return null;
    }
  }, [fetchSessions]);

  const killSession = useCallback(async (sessionId: string) => {
    try {
      const res = await fetch(`/api/v1/sessions/${sessionId}/kill`, { method: 'POST' });
      if (!res.ok) throw new Error('Failed to kill session');
      await fetchSessions();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    }
  }, [fetchSessions]);

  const deleteSession = useCallback(async (sessionId: string) => {
    try {
      const res = await fetch(`/api/v1/sessions/${sessionId}`, { method: 'DELETE' });
      if (!res.ok) throw new Error('Failed to delete session');
      await fetchSessions();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    }
  }, [fetchSessions]);

  const clearLogs = useCallback(() => {
    setLogs([]);
  }, []);

  return {
    sessions,
    logs,
    loading,
    error,
    fetchSessions,
    fetchLogs,
    createSession,
    killSession,
    deleteSession,
    clearLogs,
  };
}
