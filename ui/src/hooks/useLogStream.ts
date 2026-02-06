import { useEffect, useRef } from 'react';
import type { LogEntry } from '../types';

export function useLogStream(sessionId: string | null, onLog: (entry: LogEntry) => void) {
  const eventSourceRef = useRef<EventSource | null>(null);
  const onLogRef = useRef(onLog);
  onLogRef.current = onLog;

  useEffect(() => {
    if (!sessionId) return;

    let closed = false;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      if (closed) return;

      const es = new EventSource(`/api/v1/sessions/${sessionId}/logs/stream`);
      eventSourceRef.current = es;

      es.onmessage = (event) => {
        try {
          const entry: LogEntry = JSON.parse(event.data);
          onLogRef.current(entry);
        } catch (e) {
          console.error('Failed to parse log entry:', e);
        }
      };

      es.onerror = () => {
        es.close();
        if (!closed) {
          reconnectTimer = setTimeout(connect, 1000);
        }
      };
    }

    connect();

    return () => {
      closed = true;
      clearTimeout(reconnectTimer);
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
    };
  }, [sessionId]);
}
