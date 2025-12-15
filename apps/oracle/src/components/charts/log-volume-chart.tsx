'use client';

import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from 'recharts';

// Mock data - replace with real API data
const data = [
  { time: '00:00', info: 4000, warn: 240, error: 80 },
  { time: '04:00', info: 3000, warn: 139, error: 45 },
  { time: '08:00', info: 5000, warn: 380, error: 120 },
  { time: '12:00', info: 6000, warn: 420, error: 150 },
  { time: '16:00', info: 5500, warn: 350, error: 100 },
  { time: '20:00', info: 4500, warn: 280, error: 90 },
  { time: '24:00', info: 4200, warn: 260, error: 85 },
];

export function LogVolumeChart() {
  return (
    <ResponsiveContainer width="100%" height={300}>
      <AreaChart data={data} margin={{ top: 10, right: 10, left: 0, bottom: 0 }}>
        <defs>
          <linearGradient id="colorInfo" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#3B82F6" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#3B82F6" stopOpacity={0} />
          </linearGradient>
          <linearGradient id="colorWarn" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#F59E0B" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#F59E0B" stopOpacity={0} />
          </linearGradient>
          <linearGradient id="colorError" x1="0" y1="0" x2="0" y2="1">
            <stop offset="5%" stopColor="#EF4444" stopOpacity={0.3} />
            <stop offset="95%" stopColor="#EF4444" stopOpacity={0} />
          </linearGradient>
        </defs>
        <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
        <XAxis dataKey="time" className="text-xs text-muted-foreground" />
        <YAxis className="text-xs text-muted-foreground" />
        <Tooltip
          contentStyle={{
            backgroundColor: 'hsl(var(--card))',
            border: '1px solid hsl(var(--border))',
            borderRadius: '8px',
          }}
        />
        <Area
          type="monotone"
          dataKey="info"
          stackId="1"
          stroke="#3B82F6"
          fill="url(#colorInfo)"
          name="Info"
        />
        <Area
          type="monotone"
          dataKey="warn"
          stackId="1"
          stroke="#F59E0B"
          fill="url(#colorWarn)"
          name="Warning"
        />
        <Area
          type="monotone"
          dataKey="error"
          stackId="1"
          stroke="#EF4444"
          fill="url(#colorError)"
          name="Error"
        />
      </AreaChart>
    </ResponsiveContainer>
  );
}
