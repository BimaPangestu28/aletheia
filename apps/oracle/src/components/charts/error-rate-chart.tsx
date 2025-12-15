'use client';

import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  ReferenceLine,
} from 'recharts';

// Mock data - replace with real API data
const data = [
  { time: '00:00', rate: 1.2 },
  { time: '04:00', rate: 1.5 },
  { time: '08:00', rate: 2.8 },
  { time: '12:00', rate: 3.2 },
  { time: '16:00', rate: 2.1 },
  { time: '20:00', rate: 1.8 },
  { time: '24:00', rate: 2.0 },
];

export function ErrorRateChart() {
  return (
    <ResponsiveContainer width="100%" height={300}>
      <LineChart data={data} margin={{ top: 10, right: 10, left: 0, bottom: 0 }}>
        <CartesianGrid strokeDasharray="3 3" className="stroke-muted" />
        <XAxis dataKey="time" className="text-xs text-muted-foreground" />
        <YAxis
          className="text-xs text-muted-foreground"
          tickFormatter={(value) => `${value}%`}
        />
        <Tooltip
          contentStyle={{
            backgroundColor: 'hsl(var(--card))',
            border: '1px solid hsl(var(--border))',
            borderRadius: '8px',
          }}
          formatter={(value: number) => [`${value.toFixed(1)}%`, 'Error Rate']}
        />
        <ReferenceLine
          y={5}
          stroke="#EF4444"
          strokeDasharray="5 5"
          label={{ value: 'Threshold', fill: '#EF4444', fontSize: 12 }}
        />
        <Line
          type="monotone"
          dataKey="rate"
          stroke="#EF4444"
          strokeWidth={2}
          dot={{ fill: '#EF4444', strokeWidth: 2 }}
          activeDot={{ r: 6 }}
          name="Error Rate"
        />
      </LineChart>
    </ResponsiveContainer>
  );
}
