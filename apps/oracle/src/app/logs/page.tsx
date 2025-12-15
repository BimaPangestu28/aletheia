'use client';

import { useState } from 'react';
import { cn, formatDate, getLogLevelColor } from '@/lib/utils';
import { Search, Filter, Download, ChevronDown } from 'lucide-react';

// Mock data - replace with real API data
const mockLogs = [
  {
    id: '1',
    timestamp: new Date(Date.now() - 1000),
    traceId: '0af7651916cd43dd8448eb211c80319c',
    spanId: 'b7ad6b7169203331',
    service: 'payment-service',
    level: 'INFO',
    logType: 'http.server.request',
    body: 'Received payment request',
    httpMethod: 'POST',
    httpUrl: '/api/payments',
    httpStatusCode: 200,
    httpDurationMs: 45,
  },
  {
    id: '2',
    timestamp: new Date(Date.now() - 2000),
    traceId: '0af7651916cd43dd8448eb211c80319c',
    spanId: 'c8be7c8270314442',
    service: 'payment-service',
    level: 'ERROR',
    logType: 'error',
    body: 'Payment validation failed: insufficient funds',
    errorType: 'ValidationError',
    errorMessage: 'Insufficient funds for transaction',
  },
  {
    id: '3',
    timestamp: new Date(Date.now() - 5000),
    traceId: '1bf8762027de54ee9559fc322d91420d',
    spanId: 'd9cf8d9381425553',
    service: 'auth-service',
    level: 'INFO',
    logType: 'http.server.response',
    body: 'User authenticated successfully',
    httpMethod: 'POST',
    httpUrl: '/api/auth/login',
    httpStatusCode: 200,
    httpDurationMs: 120,
  },
  {
    id: '4',
    timestamp: new Date(Date.now() - 10000),
    traceId: '2cg9873138ef65ff0660gd433e02531e',
    spanId: 'e0dg9e0492536664',
    service: 'order-service',
    level: 'WARN',
    logType: 'db.query',
    body: 'Slow query detected',
    dbSystem: 'postgresql',
    dbOperation: 'SELECT',
    dbDurationMs: 1500,
  },
  {
    id: '5',
    timestamp: new Date(Date.now() - 15000),
    traceId: '3dh0984249fg76gg1771he544f13642f',
    spanId: 'f1eh0f1503647775',
    service: 'notification-service',
    level: 'DEBUG',
    logType: 'manual',
    body: 'Processing notification batch: 50 items',
  },
];

const levels = ['All', 'DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL'];

export default function LogsPage() {
  const [selectedLevel, setSelectedLevel] = useState('All');
  const [searchQuery, setSearchQuery] = useState('');
  const [expandedLog, setExpandedLog] = useState<string | null>(null);

  const filteredLogs = mockLogs.filter((log) => {
    if (selectedLevel !== 'All' && log.level !== selectedLevel) return false;
    if (searchQuery && !log.body.toLowerCase().includes(searchQuery.toLowerCase())) return false;
    return true;
  });

  return (
    <div className="space-y-6">
      {/* Page Title */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Logs Explorer</h1>
          <p className="text-muted-foreground">Search and filter your logs</p>
        </div>
        <button className="flex items-center gap-2 rounded-lg border bg-card px-4 py-2 text-sm hover:bg-muted">
          <Download className="h-4 w-4" />
          Export
        </button>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-4">
        {/* Search */}
        <div className="relative flex-1 min-w-[300px]">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <input
            type="text"
            placeholder="Search logs..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="h-10 w-full rounded-lg border bg-card pl-10 pr-4 text-sm outline-none focus:border-primary"
          />
        </div>

        {/* Level Filter */}
        <div className="flex items-center gap-1 rounded-lg border bg-card p-1">
          {levels.map((level) => (
            <button
              key={level}
              onClick={() => setSelectedLevel(level)}
              className={cn(
                'rounded-md px-3 py-1.5 text-sm transition-colors',
                selectedLevel === level
                  ? 'bg-primary text-primary-foreground'
                  : 'text-muted-foreground hover:text-foreground'
              )}
            >
              {level}
            </button>
          ))}
        </div>

        {/* More Filters */}
        <button className="flex items-center gap-2 rounded-lg border bg-card px-4 py-2 text-sm hover:bg-muted">
          <Filter className="h-4 w-4" />
          More Filters
        </button>
      </div>

      {/* Logs Table */}
      <div className="rounded-lg border bg-card">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b bg-muted/50">
                <th className="px-4 py-3 text-left font-medium">Timestamp</th>
                <th className="px-4 py-3 text-left font-medium">Level</th>
                <th className="px-4 py-3 text-left font-medium">Service</th>
                <th className="px-4 py-3 text-left font-medium">Message</th>
                <th className="px-4 py-3 text-left font-medium">Trace ID</th>
              </tr>
            </thead>
            <tbody>
              {filteredLogs.map((log) => (
                <>
                  <tr
                    key={log.id}
                    onClick={() => setExpandedLog(expandedLog === log.id ? null : log.id)}
                    className="cursor-pointer border-b transition-colors hover:bg-muted/50"
                  >
                    <td className="px-4 py-3 font-mono text-xs text-muted-foreground">
                      {formatDate(log.timestamp)}
                    </td>
                    <td className="px-4 py-3">
                      <span
                        className={cn(
                          'rounded px-2 py-1 text-xs font-medium',
                          getLogLevelColor(log.level)
                        )}
                      >
                        {log.level}
                      </span>
                    </td>
                    <td className="px-4 py-3">{log.service}</td>
                    <td className="max-w-md truncate px-4 py-3">{log.body}</td>
                    <td className="px-4 py-3">
                      <code className="rounded bg-muted px-2 py-1 text-xs font-mono">
                        {log.traceId.slice(0, 8)}...
                      </code>
                    </td>
                  </tr>

                  {/* Expanded Row */}
                  {expandedLog === log.id && (
                    <tr key={`${log.id}-expanded`}>
                      <td colSpan={5} className="bg-muted/30 px-4 py-4">
                        <div className="grid gap-4 lg:grid-cols-2">
                          <div>
                            <h4 className="mb-2 font-medium">Details</h4>
                            <dl className="space-y-1 text-sm">
                              <div className="flex">
                                <dt className="w-32 text-muted-foreground">Trace ID:</dt>
                                <dd className="font-mono">{log.traceId}</dd>
                              </div>
                              <div className="flex">
                                <dt className="w-32 text-muted-foreground">Span ID:</dt>
                                <dd className="font-mono">{log.spanId}</dd>
                              </div>
                              <div className="flex">
                                <dt className="w-32 text-muted-foreground">Log Type:</dt>
                                <dd>{log.logType}</dd>
                              </div>
                              {log.httpMethod && (
                                <div className="flex">
                                  <dt className="w-32 text-muted-foreground">HTTP:</dt>
                                  <dd>
                                    {log.httpMethod} {log.httpUrl} ({log.httpStatusCode}) -{' '}
                                    {log.httpDurationMs}ms
                                  </dd>
                                </div>
                              )}
                              {log.dbSystem && (
                                <div className="flex">
                                  <dt className="w-32 text-muted-foreground">Database:</dt>
                                  <dd>
                                    {log.dbSystem} {log.dbOperation} - {log.dbDurationMs}ms
                                  </dd>
                                </div>
                              )}
                            </dl>
                          </div>
                          <div>
                            <h4 className="mb-2 font-medium">Message</h4>
                            <pre className="rounded-lg bg-muted p-3 text-sm font-mono overflow-x-auto">
                              {log.body}
                            </pre>
                          </div>
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              ))}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        <div className="flex items-center justify-between border-t px-4 py-3">
          <p className="text-sm text-muted-foreground">
            Showing {filteredLogs.length} of {mockLogs.length} logs
          </p>
          <div className="flex items-center gap-2">
            <button className="rounded-lg border px-3 py-1.5 text-sm hover:bg-muted" disabled>
              Previous
            </button>
            <button className="rounded-lg border px-3 py-1.5 text-sm hover:bg-muted" disabled>
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
