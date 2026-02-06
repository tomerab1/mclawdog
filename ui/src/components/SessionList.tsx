import { useEffect } from 'react';
import type { Session } from '../types';

interface SessionListProps {
  sessions: Session[];
  selectedId: string | null;
  onSelect: (id: string) => void;
  onRefresh: () => void;
  onDelete: (id: string) => void;
  onKill: (id: string) => void;
}

export function SessionList({ sessions, selectedId, onSelect, onRefresh, onDelete, onKill }: SessionListProps) {
  useEffect(() => {
    onRefresh();
    const interval = setInterval(onRefresh, 5000);
    return () => clearInterval(interval);
  }, [onRefresh]);

  return (
    <div className="sidebar">
      <div className="sidebar-header">
        <span>Sessions</span>
        <button className="btn btn-ghost btn-sm" onClick={onRefresh}>Refresh</button>
      </div>
      <ul className="session-list">
        {sessions.map((session) => {
          const isRunning = !session.endedAt;
          const isSelected = session.id === selectedId;

          return (
            <li
              key={session.id}
              className={`session-item ${isSelected ? 'selected' : ''}`}
              onClick={() => onSelect(session.id)}
            >
              <div className="session-item-top">
                <div className="session-command">{session.command}</div>
                <div className="session-item-actions">
                  {isRunning && (
                    <button
                      className="btn-icon btn-icon-danger"
                      title="Kill process"
                      onClick={(e) => { e.stopPropagation(); onKill(session.id); }}
                    >
                      ■
                    </button>
                  )}
                  <button
                    className="btn-icon btn-icon-muted"
                    title="Delete session"
                    onClick={(e) => { e.stopPropagation(); onDelete(session.id); }}
                  >
                    ×
                  </button>
                </div>
              </div>
              <div className="session-meta">
                <span className={`session-badge ${isRunning ? 'badge-running' : 'badge-ended'}`}>
                  {isRunning ? 'running' : 'ended'}
                </span>
                <span className="session-pid">PID {session.pid}</span>
                <span className="session-matcher-badge">{session.matcher?.type || 'simple'}</span>
              </div>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
