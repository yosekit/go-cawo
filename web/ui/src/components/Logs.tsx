import { useState, useEffect, useRef } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { 
  Search, 
  Filter, 
  Download, 
  Pause, 
  Play, 
  ChevronDown,
  Radio,
  History,
  X,
  AlertCircle,
  Info,
  AlertTriangle,
  Bug
} from 'lucide-react';
import type { LogEntry, LogLevel } from '../types';
import { fetchPodLogs } from '../api';
import { useK8sData } from '../dataLayer';

const levelConfig: Record<LogLevel, { icon: typeof Info; class: string; bgClass: string }> = {
  debug: { icon: Bug, class: 'text-muted', bgClass: 'bg-muted/10' },
  info: { icon: Info, class: 'text-info', bgClass: 'bg-info/10' },
  warn: { icon: AlertTriangle, class: 'text-warning', bgClass: 'bg-warning/10' },
  error: { icon: AlertCircle, class: 'text-danger', bgClass: 'bg-danger/10' },
};

function LogLine({ log, isNew }: { log: LogEntry; isNew?: boolean }) {
  const config = levelConfig[log.level];
  const Icon = config.icon;
  
  return (
    <motion.div
      initial={isNew ? { opacity: 0, x: -20 } : false}
      animate={{ opacity: 1, x: 0 }}
      className="log-line"
    >
      <span className="log-timestamp">
        {new Date(log.timestamp).toLocaleTimeString('en-US', { 
          hour12: false,
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit',
          fractionalSecondDigits: 3,
        })}
      </span>
      <span className={`log-level flex items-center gap-1.5 ${config.class}`}>
        <Icon className="w-3 h-3" />
        {log.level.toUpperCase()}
      </span>
      <span className="shrink-0 text-muted text-xs w-20">[{log.source}]</span>
      <span className="log-message">{log.message}</span>
      {log.region && (
        <span className="shrink-0 text-xs text-muted px-2 py-0.5 bg-surface-alt rounded">
          {log.region}
        </span>
      )}
    </motion.div>
  );
}

export default function Logs() {
  const [mode, setMode] = useState<'live' | 'history'>('live');
  const [isStreaming, setIsStreaming] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [levelFilter, setLevelFilter] = useState<LogLevel | 'all'>('all');
  const [sourceFilter, setSourceFilter] = useState<string>('all');
  const [showFilters, setShowFilters] = useState(false);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [namespace, setNamespace] = useState("cawo");
  const [selectedPod, setSelectedPod] = useState("");
  const [err, setErr] = useState<string | null>(null);
  const logsContainerRef = useRef<HTMLDivElement>(null);
  const { pods } = useK8sData(namespace);
  
  // Get unique sources from logs
  const sources = [...new Set(logs.map(l => l.source))];
  
  // Poll real pod logs in live mode.
  useEffect(() => {
    if (mode !== 'live' || !isStreaming || !selectedPod) return;
    const load = async () => {
      try {
        const data = await fetchPodLogs(selectedPod, namespace);
        const lines = (data.log || "")
          .split("\n")
          .filter(Boolean)
          .slice(-200)
          .reverse();
        const nextLogs = lines.map((line, idx) => ({
          id: `${selectedPod}-${idx}-${line.slice(0, 20)}`,
          timestamp: new Date().toISOString(),
          level: line.toLowerCase().includes("error")
            ? "error"
            : line.toLowerCase().includes("warn")
              ? "warn"
              : "info",
          message: line,
          source: selectedPod,
        } as LogEntry));
        setLogs(nextLogs);
        setErr(null);
      } catch (e) {
        setErr((e as Error).message);
      }
    };
    void load();
    const interval = setInterval(() => void load(), 3000);
    return () => clearInterval(interval);
  }, [isStreaming, mode, namespace, selectedPod]);
  
  // Auto-scroll to top for new logs
  useEffect(() => {
    if (mode === 'live' && isStreaming && logsContainerRef.current) {
      logsContainerRef.current.scrollTop = 0;
    }
  }, [logs, mode, isStreaming]);
  
  const filteredLogs = logs.filter(log => {
    const matchesSearch = log.message.toLowerCase().includes(searchQuery.toLowerCase()) ||
                         log.source.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesLevel = levelFilter === 'all' || log.level === levelFilter;
    const matchesSource = sourceFilter === 'all' || log.source === sourceFilter;
    return matchesSearch && matchesLevel && matchesSource;
  });
  
  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        className="flex items-center justify-between mb-6"
      >
        <div>
          <h1 className="text-2xl font-semibold text-fg tracking-tight">Logs</h1>
          <p className="text-sm text-muted mt-1">Real-time system logs and history</p>
        </div>
        
        {/* Mode Toggle */}
        <div className="tabs">
          <button
            onClick={() => setMode('live')}
            className={`tab flex items-center gap-2 ${mode === 'live' ? 'active' : ''}`}
          >
            <Radio className={`w-3.5 h-3.5 ${mode === 'live' && isStreaming ? 'text-accent animate-pulse' : ''}`} />
            Live
          </button>
          <button
            onClick={() => setMode('history')}
            className={`tab flex items-center gap-2 ${mode === 'history' ? 'active' : ''}`}
          >
            <History className="w-3.5 h-3.5" />
            History
          </button>
        </div>
      </motion.div>
      {err && <p className="text-sm text-danger mb-3">{err}</p>}
      
      {/* Controls */}
      <div className="flex items-center gap-3 mb-4">
        <input
          value={namespace}
          onChange={(e) => setNamespace(e.target.value)}
          className="input max-w-32"
          placeholder="namespace"
        />
        <select
          value={selectedPod}
          onChange={(e) => setSelectedPod(e.target.value)}
          className="input max-w-56"
        >
          <option value="">Select pod...</option>
          {pods.map((pod) => (
            <option key={pod.name} value={pod.name}>{pod.name}</option>
          ))}
        </select>
        <div className="relative flex-1 max-w-md">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted" />
          <input
            type="text"
            placeholder="Search logs..."
            value={searchQuery}
            onChange={e => setSearchQuery(e.target.value)}
            className="input pl-10"
          />
          {searchQuery && (
            <button
              onClick={() => setSearchQuery('')}
              className="absolute right-3 top-1/2 -translate-y-1/2"
            >
              <X className="w-4 h-4 text-muted hover:text-fg" />
            </button>
          )}
        </div>
        
        {/* Filters */}
        <div className="relative">
          <button
            onClick={() => setShowFilters(!showFilters)}
            className="btn btn-secondary"
          >
            <Filter className="w-4 h-4" />
            Filter
            <ChevronDown className={`w-4 h-4 transition-transform ${showFilters ? 'rotate-180' : ''}`} />
          </button>
          
          <AnimatePresence>
            {showFilters && (
              <motion.div
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: 10 }}
                className="absolute top-full right-0 mt-2 w-56 bg-surface border border-border rounded-lg shadow-card p-3 z-10"
              >
                <div className="mb-3">
                  <p className="text-xs text-muted mb-2">Level</p>
                  <div className="flex flex-wrap gap-1">
                    {(['all', 'debug', 'info', 'warn', 'error'] as const).map(level => (
                      <button
                        key={level}
                        onClick={() => setLevelFilter(level)}
                        className={`px-2 py-1 rounded text-xs transition-colors ${
                          levelFilter === level 
                            ? 'bg-surface-alt text-fg' 
                            : 'text-muted-fg hover:bg-surface-alt hover:text-fg'
                        }`}
                      >
                        {level === 'all' ? 'All' : level.toUpperCase()}
                      </button>
                    ))}
                  </div>
                </div>
                
                <div>
                  <p className="text-xs text-muted mb-2">Source</p>
                  <select
                    value={sourceFilter}
                    onChange={e => setSourceFilter(e.target.value)}
                    className="input py-1.5 text-sm"
                  >
                    <option value="all">All sources</option>
                    {sources.map(src => (
                      <option key={src} value={src}>{src}</option>
                    ))}
                  </select>
                </div>
              </motion.div>
            )}
          </AnimatePresence>
        </div>
        
        {/* Live controls */}
        {mode === 'live' && (
          <button
            onClick={() => setIsStreaming(!isStreaming)}
            className={`btn ${isStreaming ? 'btn-secondary' : 'btn-primary'}`}
          >
            {isStreaming ? <Pause className="w-4 h-4" /> : <Play className="w-4 h-4" />}
            {isStreaming ? 'Pause' : 'Resume'}
          </button>
        )}
        
        <button className="btn btn-secondary">
          <Download className="w-4 h-4" />
          Export
        </button>
      </div>
      
      {/* Stats bar */}
      <div className="flex items-center gap-4 mb-4 text-sm">
        <span className="text-muted">
          Showing <span className="text-fg font-medium">{filteredLogs.length}</span> logs
        </span>
        {mode === 'live' && isStreaming && (
          <span className="flex items-center gap-2 text-accent">
            <span className="w-2 h-2 rounded-full bg-accent animate-pulse" />
            Streaming
          </span>
        )}
        <div className="flex items-center gap-3 ml-auto">
          {(['debug', 'info', 'warn', 'error'] as const).map(level => {
            const count = filteredLogs.filter(l => l.level === level).length;
            const config = levelConfig[level];
            return (
              <span key={level} className={`flex items-center gap-1.5 ${config.class}`}>
                <span className={`w-2 h-2 rounded-full ${config.bgClass}`} />
                {count}
              </span>
            );
          })}
        </div>
      </div>
      
      {/* Logs container */}
      <div 
        ref={logsContainerRef}
        className="log-viewer flex-1 overflow-y-auto"
      >
        {filteredLogs.length > 0 ? (
          filteredLogs.map(log => (
            <LogLine 
              key={log.id} 
              log={log} 
            />
          ))
        ) : (
          <div className="empty-state py-12">
            <Search className="empty-state-icon" />
            <h3 className="empty-state-title">No logs found</h3>
            <p className="empty-state-description">
              {searchQuery || levelFilter !== 'all' || sourceFilter !== 'all'
                ? 'Try adjusting your filters'
                : 'Waiting for new log entries...'}
            </p>
          </div>
        )}
      </div>
    </div>
  );
}
