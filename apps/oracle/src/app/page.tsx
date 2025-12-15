'use client';

import { MetricCard } from '@/components/metric-card';
import { LogVolumeChart } from '@/components/charts/log-volume-chart';
import { ErrorRateChart } from '@/components/charts/error-rate-chart';
import { RecentErrors } from '@/components/recent-errors';
import { Activity, AlertTriangle, Clock, Server } from 'lucide-react';

// Mock data - replace with real API calls
const metrics = {
  totalLogs: 152340,
  errorRate: 2.3,
  avgLatency: 45,
  services: 12,
};

export default function DashboardPage() {
  return (
    <div className="space-y-6">
      {/* Page Title */}
      <div>
        <h1 className="text-2xl font-semibold">Dashboard</h1>
        <p className="text-muted-foreground">Overview of your observability data</p>
      </div>

      {/* Metrics Cards */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <MetricCard
          title="Total Logs"
          value={metrics.totalLogs}
          icon={Activity}
          trend={{ value: 12, isPositive: true }}
          format="number"
        />
        <MetricCard
          title="Error Rate"
          value={metrics.errorRate}
          icon={AlertTriangle}
          trend={{ value: 0.5, isPositive: false }}
          format="percent"
          variant="warning"
        />
        <MetricCard
          title="Avg Latency"
          value={metrics.avgLatency}
          icon={Clock}
          trend={{ value: 5, isPositive: false }}
          format="ms"
        />
        <MetricCard
          title="Services"
          value={metrics.services}
          icon={Server}
          format="number"
        />
      </div>

      {/* Charts */}
      <div className="grid gap-6 lg:grid-cols-2">
        <div className="rounded-lg border bg-card p-6">
          <h3 className="mb-4 font-semibold">Log Volume (Last 24h)</h3>
          <LogVolumeChart />
        </div>
        <div className="rounded-lg border bg-card p-6">
          <h3 className="mb-4 font-semibold">Error Rate (Last 24h)</h3>
          <ErrorRateChart />
        </div>
      </div>

      {/* Recent Errors */}
      <div className="rounded-lg border bg-card p-6">
        <h3 className="mb-4 font-semibold">Recent Errors</h3>
        <RecentErrors />
      </div>
    </div>
  );
}
