import type { Session } from '../types';

interface SessionInfoProps {
  session: Session | null;
}

export function SessionInfo({ session }: SessionInfoProps) {
  if (!session) {
    return (
      <div className="session-info">
        <span className="session-info-hint">Select a session to view logs</span>
      </div>
    );
  }

  const isRunning = !session.endedAt;
  const started = new Date(session.startedAt).toLocaleTimeString('en-US', { hour12: false });

  return (
    <div className="session-info">
      <span className="session-info-item">
        <span className="session-info-label">cmd</span>
        <span className="session-info-value">{session.command}</span>
      </span>
      <span className="session-info-item">
        <span className="session-info-label">pid</span>
        <span className="session-info-value">{session.pid}</span>
      </span>
      <span className="session-info-item">
        <span className="session-info-label">started</span>
        <span className="session-info-value">{started}</span>
      </span>
      <span className="session-info-item">
        <span className="session-info-label">status</span>
        <span className={`session-info-value ${isRunning ? 'text-running' : 'text-muted'}`}>
          {isRunning ? 'running' : 'ended'}
        </span>
      </span>
      <span className="session-info-item">
        <span className="session-info-label">matcher</span>
        <span className="session-info-value">{session.matcher?.type || 'simple'}</span>
      </span>
    </div>
  );
}
