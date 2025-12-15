import { cn, formatNumber } from '@/lib/utils';
import { LucideIcon, TrendingDown, TrendingUp } from 'lucide-react';

interface MetricCardProps {
  title: string;
  value: number;
  icon: LucideIcon;
  trend?: {
    value: number;
    isPositive: boolean;
  };
  format?: 'number' | 'percent' | 'ms';
  variant?: 'default' | 'warning' | 'error';
}

export function MetricCard({
  title,
  value,
  icon: Icon,
  trend,
  format = 'number',
  variant = 'default',
}: MetricCardProps) {
  const formattedValue = () => {
    switch (format) {
      case 'percent':
        return `${value.toFixed(1)}%`;
      case 'ms':
        return `${value}ms`;
      default:
        return formatNumber(value);
    }
  };

  return (
    <div
      className={cn(
        'rounded-lg border bg-card p-6',
        variant === 'warning' && 'border-yellow-500/50',
        variant === 'error' && 'border-red-500/50'
      )}
    >
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium text-muted-foreground">{title}</span>
        <Icon
          className={cn(
            'h-5 w-5',
            variant === 'default' && 'text-muted-foreground',
            variant === 'warning' && 'text-yellow-500',
            variant === 'error' && 'text-red-500'
          )}
        />
      </div>

      <div className="mt-2 flex items-baseline gap-2">
        <span className="text-3xl font-semibold">{formattedValue()}</span>

        {trend && (
          <span
            className={cn(
              'flex items-center text-sm',
              trend.isPositive ? 'text-green-500' : 'text-red-500'
            )}
          >
            {trend.isPositive ? (
              <TrendingUp className="mr-1 h-4 w-4" />
            ) : (
              <TrendingDown className="mr-1 h-4 w-4" />
            )}
            {trend.value}%
          </span>
        )}
      </div>
    </div>
  );
}
