export interface LogEntry {
  id: string;
  timestamp: string;
  level: 'stdout' | 'stderr';
  message: string;
  sessionId: string;
}

export interface MatcherConfig {
  type: 'simple' | 'boundary';
  pattern?: string;
}

export interface Session {
  id: string;
  command: string;
  startedAt: string;
  endedAt?: string;
  pid: number;
  matcher: MatcherConfig;
}
