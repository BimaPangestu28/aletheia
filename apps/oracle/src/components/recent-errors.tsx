'use client';

import { cn, formatDate, getLogLevelColor } from '@/lib/utils';

// Mock data - replace with real API data
const recentErrors = [
  {
    id: '1',
    timestamp: new Date(Date.now() - 2 * 60 * 1000),
    level: 'ERROR',
    service: 'payment-service',
    message: 'Payment failed: insufficient funds for user USR-123',
    traceId: 'abc123def456',
  },
  {
    id: '2',
    timestamp: new Date(Date.now() - 5 * 60 * 1000),
    level: 'ERROR',
    service: 'auth-service',
    message: 'Token expired for session SES-789',
    traceId: 'def456ghi789',
  },
  {
    id: '3',
    timestamp: new Date(Date.now() - 10 * 60 * 1000),
    level: 'FATAL',
    service: 'order-service',
    message: 'Database connection timeout after 30s',
    traceId: 'ghi789jkl012',
  },
  {
    id: '4',
    timestamp: new Date(Date.now() - 15 * 60 * 1000),
    level: 'ERROR',
    service: 'notification-service',
    message: 'Failed to send email: SMTP connection refused',
    traceId: 'jkl012mno345',
  },
  {
    id: '5',
    timestamp: new Date(Date.now() - 20 * 60 * 1000),
    level: 'ERROR',
    service: 'inventory-service',
    message: 'Stock update failed: concurrent modification exception',
    traceId: 'mno345pqr678',
  },
];

export function RecentErrors() {
  if (recentErrors.length === 0) {
    return (
      <div className="flex h-32 items-center justify-center text-muted-foreground">
        No recent errors
      </div>
    );
  }

  return (
    <div className="space-y-2">
      {recentErrors.map((error) => (
        <div
          key={error.id}
          className="flex items-start gap-4 rounded-lg border p-4 transition-colors hover:bg-muted/50"
        >
          <span
            className={cn(
              'rounded px-2 py-1 text-xs font-medium',
              getLogLevelColor(error.level)
            )}
          >
            {error.level}
          </span>

          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2">
              <span className="font-medium">{error.service}</span>
              <span className="text-xs text-muted-foreground">
                {formatDate(error.timestamp)}
              </span>
            </div>
            <p className="mt-1 truncate text-sm text-muted-foreground">
              {error.message}
            </p>
          </div>

          <code className="rounded bg-muted px-2 py-1 text-xs font-mono">
            {error.traceId.slice(0, 8)}...
          </code>
        </div>
      ))}
    </div>
  );
}
