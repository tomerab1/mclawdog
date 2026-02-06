import type { ReactNode, CSSProperties } from 'react';
import { useEffect, useRef, useState, useCallback } from 'react';
import { List, useDynamicRowHeight, type ListImperativeAPI } from 'react-window';
import type { LogEntry } from '../types';

interface LogViewerProps {
  logs: LogEntry[];
  autoScroll?: boolean;
  highlightRegex?: RegExp | null;
}

// Strip ANSI escape codes from log messages
const stripAnsi = (str: string): string => {
  // eslint-disable-next-line no-control-regex
  return str.replace(/\x1b\[[0-9;]*m/g, '');
};

// Highlight matching text with regex
const highlightText = (text: string, regex: RegExp | null | undefined): ReactNode => {
  if (!regex) return text;

  const parts: ReactNode[] = [];
  let lastIndex = 0;
  let match;

  // Create a new regex with global flag for matching all occurrences
  const globalRegex = new RegExp(regex.source, 'gi');

  while ((match = globalRegex.exec(text)) !== null) {
    // Add text before match
    if (match.index > lastIndex) {
      parts.push(text.slice(lastIndex, match.index));
    }
    // Add highlighted match
    parts.push(
      <mark key={match.index} className="log-highlight">
        {match[0]}
      </mark>
    );
    lastIndex = globalRegex.lastIndex;
  }

  // Add remaining text
  if (lastIndex < text.length) {
    parts.push(text.slice(lastIndex));
  }

  return parts.length > 0 ? parts : text;
};

const formatTime = (timestamp: string) => {
  return new Date(timestamp).toLocaleTimeString('en-US', {
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    fractionalSecondDigits: 3,
  });
};

const ROW_HEIGHT = 24;

interface RowProps {
  logs: LogEntry[];
  highlightRegex: RegExp | null | undefined;
  expandedIds: Set<string>;
  onToggleExpand: (id: string) => void;
}

// Row component receives index and style from List, plus our custom RowProps
function LogRow({
  index,
  style,
  logs,
  highlightRegex,
  expandedIds,
  onToggleExpand,
}: {
  index: number;
  style: CSSProperties;
  logs: LogEntry[];
  highlightRegex: RegExp | null | undefined;
  expandedIds: Set<string>;
  onToggleExpand: (id: string) => void;
}) {
  const entry = logs[index];
  const isExpanded = expandedIds.has(entry.id);
  const cleanMessage = stripAnsi(entry.message);

  return (
    <div
      style={style}
      className={`log-entry ${entry.level === 'stderr' ? 'log-error' : ''} ${isExpanded ? 'log-expanded' : ''}`}
      onClick={() => onToggleExpand(entry.id)}
    >
      <span className="log-time">{formatTime(entry.timestamp)}</span>
      <span className="log-level">{entry.level}</span>
      <span className="log-message">
        {highlightText(cleanMessage, highlightRegex)}
      </span>
    </div>
  );
}

export function LogViewer({ logs, autoScroll = true, highlightRegex }: LogViewerProps) {
  const listRef = useRef<ListImperativeAPI>(null);
  const prevLogsLengthRef = useRef(logs.length);
  const [expandedIds, setExpandedIds] = useState<Set<string>>(new Set());

  // Use dynamic row height for expandable rows
  // ResizeObserver automatically detects height changes — no key needed
  const dynamicRowHeight = useDynamicRowHeight({
    defaultRowHeight: ROW_HEIGHT,
  });

  const handleToggleExpand = useCallback((id: string) => {
    setExpandedIds(prev => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  }, []);

  // Auto-scroll to bottom when new logs arrive
  useEffect(() => {
    if (autoScroll && listRef.current && logs.length > 0 && logs.length !== prevLogsLengthRef.current) {
      listRef.current.scrollToRow({ index: logs.length - 1, align: 'end' });
    }
    prevLogsLengthRef.current = logs.length;
  }, [logs.length, autoScroll]);

  if (logs.length === 0) {
    return (
      <div className="log-viewer">
        <div className="log-empty">Select a session to view logs</div>
      </div>
    );
  }

  return (
    <List<RowProps>
      className="log-viewer log-viewer-virtual"
      listRef={listRef}
      rowCount={logs.length}
      rowHeight={dynamicRowHeight}
      rowComponent={LogRow}
      rowProps={{ logs, highlightRegex, expandedIds, onToggleExpand: handleToggleExpand }}
      overscanCount={20}
      style={{ height: '100%' }}
    />
  );
}
