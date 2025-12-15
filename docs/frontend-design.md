# Frontend Design System

## Design Philosophy

Aletheia UI dibangun dengan prinsip-prinsip berikut:

- **Clarity**: Informasi harus mudah dibaca dan dipahami dalam sekejap
- **Efficiency**: Navigasi cepat ke data yang dibutuhkan dengan minimal clicks
- **Density**: Menampilkan banyak informasi tanpa overwhelming
- **Consistency**: Pattern yang konsisten di seluruh aplikasi
- **Accessibility**: Dapat diakses oleh semua pengguna

## Tech Stack

| Technology | Purpose |
|------------|---------|
| Next.js 14+ | React framework dengan App Router |
| TypeScript | Type safety |
| Tailwind CSS | Utility-first styling |
| shadcn/ui | UI component library |
| Recharts | Data visualization |
| Zustand | State management |
| TanStack Query | Server state & caching |
| Lucide React | Icon library |

---

## Typography

### Font Families

```css
/* Primary Font - UI Elements */
--font-sans: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;

/* Monospace Font - Log Content & Code */
--font-mono: 'JetBrains Mono', 'Fira Code', 'Consolas', monospace;
```

### Font Installation

```bash
# Install via npm (next/font)
npm install @fontsource/inter @fontsource/jetbrains-mono
```

```typescript
// app/layout.tsx
import { Inter, JetBrains_Mono } from 'next/font/google';

const inter = Inter({
  subsets: ['latin'],
  variable: '--font-sans',
});

const jetbrainsMono = JetBrains_Mono({
  subsets: ['latin'],
  variable: '--font-mono',
});
```

### Font Scale

| Name | Size | Line Height | Weight | Usage |
|------|------|-------------|--------|-------|
| `text-xs` | 12px | 16px | 400 | Labels, badges, timestamps |
| `text-sm` | 14px | 20px | 400 | Body text, table cells |
| `text-base` | 16px | 24px | 400 | Primary content |
| `text-lg` | 18px | 28px | 500 | Section headers |
| `text-xl` | 20px | 28px | 600 | Page titles |
| `text-2xl` | 24px | 32px | 700 | Dashboard metrics |
| `text-3xl` | 30px | 36px | 700 | Hero numbers |

### Font Weights

| Weight | Value | Usage |
|--------|-------|-------|
| Regular | 400 | Body text, descriptions |
| Medium | 500 | Labels, navigation items |
| Semibold | 600 | Headers, important text |
| Bold | 700 | Metrics, emphasis |

---

## Color Palette

### Brand Colors

```css
/* Primary - Indigo */
--primary-50: #EEF2FF;
--primary-100: #E0E7FF;
--primary-200: #C7D2FE;
--primary-300: #A5B4FC;
--primary-400: #818CF8;
--primary-500: #6366F1;  /* Main */
--primary-600: #4F46E5;  /* Hover */
--primary-700: #4338CA;
--primary-800: #3730A3;
--primary-900: #312E81;
```

### Semantic Colors

| Purpose | Light Mode | Dark Mode |
|---------|------------|-----------|
| Background | `#FFFFFF` | `#0F172A` |
| Surface | `#F8FAFC` | `#1E293B` |
| Surface Elevated | `#FFFFFF` | `#334155` |
| Border | `#E2E8F0` | `#334155` |
| Border Hover | `#CBD5E1` | `#475569` |
| Text Primary | `#0F172A` | `#F8FAFC` |
| Text Secondary | `#64748B` | `#94A3B8` |
| Text Muted | `#94A3B8` | `#64748B` |

### Log Level Colors

```css
/* DEBUG - Gray */
--level-debug: #6B7280;
--level-debug-bg: #F3F4F6;
--level-debug-bg-dark: #374151;

/* INFO - Blue */
--level-info: #3B82F6;
--level-info-bg: #EFF6FF;
--level-info-bg-dark: #1E3A5F;

/* WARN - Amber */
--level-warn: #F59E0B;
--level-warn-bg: #FFFBEB;
--level-warn-bg-dark: #78350F;

/* ERROR - Red */
--level-error: #EF4444;
--level-error-bg: #FEF2F2;
--level-error-bg-dark: #7F1D1D;

/* FATAL - Purple */
--level-fatal: #7C3AED;
--level-fatal-bg: #F5F3FF;
--level-fatal-bg-dark: #4C1D95;
```

### Status Colors

```css
/* Success */
--success: #10B981;
--success-bg: #ECFDF5;

/* Warning */
--warning: #F59E0B;
--warning-bg: #FFFBEB;

/* Error */
--error: #EF4444;
--error-bg: #FEF2F2;

/* Info */
--info: #3B82F6;
--info-bg: #EFF6FF;
```

---

## Component Library

### Base Components (shadcn/ui)

Install shadcn/ui components:

```bash
npx shadcn@latest init

# Install required components
npx shadcn@latest add button
npx shadcn@latest add input
npx shadcn@latest add select
npx shadcn@latest add table
npx shadcn@latest add card
npx shadcn@latest add badge
npx shadcn@latest add dialog
npx shadcn@latest add dropdown-menu
npx shadcn@latest add tabs
npx shadcn@latest add toast
npx shadcn@latest add skeleton
npx shadcn@latest add sheet
npx shadcn@latest add command
npx shadcn@latest add calendar
npx shadcn@latest add popover
npx shadcn@latest add scroll-area
npx shadcn@latest add separator
npx shadcn@latest add tooltip
npx shadcn@latest add switch
```

### Custom Components

#### LogLevelBadge

Badge dengan warna sesuai log level.

```tsx
// components/log-level-badge.tsx
interface LogLevelBadgeProps {
  level: 'DEBUG' | 'INFO' | 'WARN' | 'ERROR' | 'FATAL';
}

const levelStyles = {
  DEBUG: 'bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-300',
  INFO: 'bg-blue-100 text-blue-700 dark:bg-blue-900 dark:text-blue-300',
  WARN: 'bg-amber-100 text-amber-700 dark:bg-amber-900 dark:text-amber-300',
  ERROR: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  FATAL: 'bg-purple-100 text-purple-700 dark:bg-purple-900 dark:text-purple-300',
};

export function LogLevelBadge({ level }: LogLevelBadgeProps) {
  return (
    <span className={cn(
      'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium',
      levelStyles[level]
    )}>
      {level}
    </span>
  );
}
```

#### MetricCard

Card untuk menampilkan single metric dengan trend indicator.

```tsx
// components/metric-card.tsx
interface MetricCardProps {
  title: string;
  value: string | number;
  change?: number;
  changeLabel?: string;
  icon?: React.ReactNode;
}

export function MetricCard({ title, value, change, changeLabel, icon }: MetricCardProps) {
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between pb-2">
        <CardTitle className="text-sm font-medium text-muted-foreground">
          {title}
        </CardTitle>
        {icon}
      </CardHeader>
      <CardContent>
        <div className="text-2xl font-bold">{value}</div>
        {change !== undefined && (
          <p className={cn(
            'text-xs',
            change > 0 ? 'text-red-500' : 'text-green-500'
          )}>
            {change > 0 ? '+' : ''}{change}% {changeLabel}
          </p>
        )}
      </CardContent>
    </Card>
  );
}
```

#### TimeRangePicker

Date range selector dengan preset options.

```tsx
// components/time-range-picker.tsx
const presets = [
  { label: 'Last 15 minutes', value: '15m' },
  { label: 'Last 1 hour', value: '1h' },
  { label: 'Last 6 hours', value: '6h' },
  { label: 'Last 24 hours', value: '24h' },
  { label: 'Last 7 days', value: '7d' },
  { label: 'Custom', value: 'custom' },
];

export function TimeRangePicker({ value, onChange }: TimeRangePickerProps) {
  // Implementation with Calendar and Popover
}
```

#### ServiceSelector

Multi-select dropdown untuk filter service.

```tsx
// components/service-selector.tsx
export function ServiceSelector({ services, selected, onChange }: ServiceSelectorProps) {
  return (
    <Command>
      <CommandInput placeholder="Search services..." />
      <CommandList>
        {services.map((service) => (
          <CommandItem key={service} onSelect={() => onChange(service)}>
            <Check className={cn(
              'mr-2 h-4 w-4',
              selected.includes(service) ? 'opacity-100' : 'opacity-0'
            )} />
            {service}
          </CommandItem>
        ))}
      </CommandList>
    </Command>
  );
}
```

---

## Layout Structure

### Main Layout

```
┌─────────────────────────────────────────────────────────────────────────┐
│ Header (h-14)                                                           │
│ ┌─────────────────────────────────────┐  ┌────────────────────────────┐│
│ │ Logo          Project Selector      │  │ Theme Toggle │ User Menu  ││
│ └─────────────────────────────────────┘  └────────────────────────────┘│
├───────────────┬─────────────────────────────────────────────────────────┤
│ Sidebar       │ Main Content Area                                       │
│ (w-64)        │ (flex-1)                                                │
│               │                                                         │
│ ┌───────────┐ │ ┌─────────────────────────────────────────────────────┐│
│ │ Dashboard │ │ │                                                     ││
│ ├───────────┤ │ │                                                     ││
│ │ Logs      │ │ │                                                     ││
│ ├───────────┤ │ │                                                     ││
│ │ Live Tail │ │ │               Page Content                          ││
│ ├───────────┤ │ │                                                     ││
│ │ Alerts    │ │ │                                                     ││
│ ├───────────┤ │ │                                                     ││
│ │ Settings  │ │ │                                                     ││
│ └───────────┘ │ └─────────────────────────────────────────────────────┘│
│               │                                                         │
└───────────────┴─────────────────────────────────────────────────────────┘
```

### Layout Code Structure

```tsx
// app/layout.tsx
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body className={cn(inter.variable, jetbrainsMono.variable)}>
        <ThemeProvider attribute="class" defaultTheme="system">
          <div className="flex h-screen overflow-hidden">
            <Sidebar />
            <div className="flex flex-1 flex-col overflow-hidden">
              <Header />
              <main className="flex-1 overflow-y-auto bg-background p-6">
                {children}
              </main>
            </div>
          </div>
        </ThemeProvider>
      </body>
    </html>
  );
}
```

---

## Page Layouts

### Dashboard (/)

```
┌──────────────────────────────────────────────────────────────────────┐
│ Dashboard                                               [Time Range] │
├──────────────────────────────────────────────────────────────────────┤
│                                                                      │
│ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ │
│ │  Total Logs  │ │  Error Rate  │ │ Avg Latency  │ │   Services   │ │
│ │    152.3K    │ │    2.3%      │ │    45ms      │ │      12      │ │
│ │   ↑ 12%      │ │   ↓ 0.5%    │ │   ↑ 5ms     │ │   +2 new     │ │
│ └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘ │
│                                                                      │
│ ┌────────────────────────────────┐ ┌────────────────────────────────┐│
│ │ Log Volume                     │ │ Error Rate                     ││
│ │ ┌────────────────────────────┐ │ │ ┌────────────────────────────┐ ││
│ │ │                            │ │ │ │                            │ ││
│ │ │    [Line Chart]            │ │ │ │    [Line Chart]            │ ││
│ │ │                            │ │ │ │                            │ ││
│ │ └────────────────────────────┘ │ │ └────────────────────────────┘ ││
│ └────────────────────────────────┘ └────────────────────────────────┘│
│                                                                      │
│ ┌────────────────────────────────────────────────────────────────────┐│
│ │ Recent Errors                                          [View All] ││
│ ├────────────────────────────────────────────────────────────────────┤│
│ │ [ERROR] payment-service: Payment failed - insufficient funds  2m  ││
│ │ [ERROR] auth-service: Invalid token signature                 5m  ││
│ │ [ERROR] order-service: Database connection timeout           10m  ││
│ │ [FATAL] notification-service: Service crashed               15m  ││
│ └────────────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────────┘
```

### Logs Explorer (/logs)

```
┌──────────────────────────────────────────────────────────────────────┐
│ Logs Explorer                                                        │
├──────────────────────────────────────────────────────────────────────┤
│ Filters                                                              │
│ ┌──────────┐ ┌──────────┐ ┌──────────────┐ ┌────────────────────────┐│
│ │ Service ▼│ │ Level  ▼ │ │ Time Range ▼ │ │ Search logs...      🔍││
│ └──────────┘ └──────────┘ └──────────────┘ └────────────────────────┘│
│                                                                      │
│ [Clear Filters]                              Showing 1-100 of 15,234 │
├──────────────────────────────────────────────────────────────────────┤
│ ┌────────────┬─────────────┬───────┬─────────────────────────┬─────┐ │
│ │ Timestamp  │ Service     │ Level │ Message                 │     │ │
│ ├────────────┼─────────────┼───────┼─────────────────────────┼─────┤ │
│ │ 10:30:00   │ payment     │ ERROR │ Payment failed: insuff… │  ▶  │ │
│ ├────────────┼─────────────┼───────┼─────────────────────────┼─────┤ │
│ │ 10:29:55   │ auth        │ INFO  │ User login successful   │  ▶  │ │
│ ├────────────┼─────────────┼───────┼─────────────────────────┼─────┤ │
│ │ 10:29:50   │ order       │ WARN  │ High latency detected…  │  ▶  │ │
│ ├────────────┼─────────────┼───────┼─────────────────────────┼─────┤ │
│ │ 10:29:45   │ api-gateway │ DEBUG │ Request received        │  ▶  │ │
│ └────────────┴─────────────┴───────┴─────────────────────────┴─────┘ │
│                                                                      │
│                    ← 1 2 3 4 5 ... 153 →                            │
└──────────────────────────────────────────────────────────────────────┘
```

### Log Detail Modal

```
┌──────────────────────────────────────────────────────────────────────┐
│ Log Details                                                     [X]  │
├──────────────────────────────────────────────────────────────────────┤
│                                                                      │
│ Timestamp    2024-01-15 10:30:00.123                                │
│ Service      payment-service                                        │
│ Level        [ERROR]                                                 │
│ Host         server-01                                               │
│ Environment  production                                              │
│ Trace ID     550e8400-e29b-41d4-a716-446655440000  [Copy] [Trace]   │
│                                                                      │
├──────────────────────────────────────────────────────────────────────┤
│ Message                                                              │
│ ┌──────────────────────────────────────────────────────────────────┐ │
│ │ Payment failed: insufficient funds                               │ │
│ │                                                                  │ │
│ │ User attempted to make a payment of $150.00 but account         │ │
│ │ balance is only $45.00                                          │ │
│ └──────────────────────────────────────────────────────────────────┘ │
│                                                                      │
├──────────────────────────────────────────────────────────────────────┤
│ Attributes                                                           │
│ ┌─────────────────┬────────────────────────────────────────────────┐ │
│ │ order_id        │ ORD-123                                        │ │
│ │ user_id         │ USR-456                                        │ │
│ │ amount          │ 150.00                                         │ │
│ │ currency        │ USD                                            │ │
│ │ payment_method  │ credit_card                                    │ │
│ └─────────────────┴────────────────────────────────────────────────┘ │
│                                                                      │
│                                                      [Copy JSON]     │
└──────────────────────────────────────────────────────────────────────┘
```

### Live Tail (/live)

```
┌──────────────────────────────────────────────────────────────────────┐
│ Live Tail                                                            │
├──────────────────────────────────────────────────────────────────────┤
│ ┌────────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────────┐│
│ │ ● Connected│ │ Service ▼│ │ Level  ▼ │ │ ⏸ Pause    │ 🔄 Clear  ││
│ └────────────┘ └──────────┘ └──────────┘ └──────────────────────────┘│
├──────────────────────────────────────────────────────────────────────┤
│ ┌──────────────────────────────────────────────────────────────────┐ │
│ │ 10:30:05.123 INFO  api-gateway     Request received GET /api/... │ │
│ │ 10:30:05.145 INFO  auth-service    Validating token...          │ │
│ │ 10:30:05.167 INFO  auth-service    Token valid for user USR-123 │ │
│ │ 10:30:05.189 INFO  payment-service Processing payment ORD-456   │ │
│ │ 10:30:05.234 ERROR payment-service Payment failed: insufficient │ │
│ │ 10:30:05.256 WARN  order-service   Order status updated: failed │ │
│ │ 10:30:06.001 INFO  notification    Sending failure notification │ │
│ │ 10:30:06.123 INFO  api-gateway     Response sent 402            │ │
│ │ ▌                                                                │ │
│ └──────────────────────────────────────────────────────────────────┘ │
│                                                                      │
│                                            Log Rate: 45 logs/sec     │
└──────────────────────────────────────────────────────────────────────┘
```

### Settings (/settings)

```
┌──────────────────────────────────────────────────────────────────────┐
│ Settings                                                             │
├──────────────────────────────────────────────────────────────────────┤
│ ┌──────────────────┐                                                 │
│ │ General          │                                                 │
│ │ Projects         │◀─────────────────────────────────────────────── │
│ │ API Keys         │                                                 │
│ │ Alerts           │                                                 │
│ │ Team             │                                                 │
│ └──────────────────┘                                                 │
│                                                                      │
│ ┌────────────────────────────────────────────────────────────────────┐│
│ │ Projects                                        [+ New Project]   ││
│ ├────────────────────────────────────────────────────────────────────┤│
│ │ ┌──────────────────────────────────────────────────────────────┐  ││
│ │ │ E-Commerce Platform                                          │  ││
│ │ │ API Key: ak_xK9m2... [Show] [Copy] [Regenerate]             │  ││
│ │ │ Created: Jan 1, 2024  │  Logs: 1.5M  │  Retention: 30 days  │  ││
│ │ └──────────────────────────────────────────────────────────────┘  ││
│ │                                                                    ││
│ │ ┌──────────────────────────────────────────────────────────────┐  ││
│ │ │ Mobile App                                                   │  ││
│ │ │ API Key: ak_pQ8n3... [Show] [Copy] [Regenerate]             │  ││
│ │ │ Created: Jan 5, 2024  │  Logs: 500K  │  Retention: 30 days  │  ││
│ │ └──────────────────────────────────────────────────────────────┘  ││
│ └────────────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────────┘
```

---

## Responsive Design

### Breakpoints

| Breakpoint | Width | Layout Changes |
|------------|-------|----------------|
| `sm` | 640px | Mobile: Sidebar hidden |
| `md` | 768px | Tablet: Sidebar collapsed |
| `lg` | 1024px | Desktop: Full sidebar |
| `xl` | 1280px | Wide: Extra padding |
| `2xl` | 1536px | Ultra-wide: Max content width |

### Mobile Adaptations

```tsx
// Mobile: Sidebar as Sheet
<Sheet>
  <SheetTrigger asChild>
    <Button variant="ghost" size="icon" className="lg:hidden">
      <Menu className="h-5 w-5" />
    </Button>
  </SheetTrigger>
  <SheetContent side="left" className="w-64 p-0">
    <SidebarContent />
  </SheetContent>
</Sheet>

// Desktop: Fixed sidebar
<aside className="hidden lg:flex w-64 flex-col border-r">
  <SidebarContent />
</aside>
```

### Table Responsiveness

```tsx
// Mobile: Card view for logs
<div className="block md:hidden">
  {logs.map((log) => (
    <LogCard key={log.id} log={log} />
  ))}
</div>

// Desktop: Table view
<div className="hidden md:block">
  <LogTable logs={logs} />
</div>
```

---

## Icons

Using Lucide React untuk consistency dengan shadcn/ui.

### Icon Usage

```tsx
import {
  // Navigation
  LayoutDashboard,
  FileText,
  Radio,
  Bell,
  Settings,

  // Actions
  Search,
  Filter,
  Download,
  RefreshCw,
  Copy,
  ExternalLink,

  // Media Controls
  Pause,
  Play,

  // Theme
  Moon,
  Sun,

  // Status
  Check,
  X,
  AlertCircle,
  AlertTriangle,
  Info,

  // UI
  ChevronDown,
  ChevronRight,
  ChevronLeft,
  MoreHorizontal,
  Menu,
} from 'lucide-react';
```

### Icon Sizes

| Context | Size | Class |
|---------|------|-------|
| Navigation | 20px | `h-5 w-5` |
| Buttons | 16px | `h-4 w-4` |
| Badges | 12px | `h-3 w-3` |
| Large | 24px | `h-6 w-6` |

---

## Dark Mode

### Implementation

```tsx
// providers/theme-provider.tsx
import { ThemeProvider as NextThemesProvider } from 'next-themes';

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  return (
    <NextThemesProvider
      attribute="class"
      defaultTheme="system"
      enableSystem
      disableTransitionOnChange
    >
      {children}
    </NextThemesProvider>
  );
}

// components/theme-toggle.tsx
export function ThemeToggle() {
  const { theme, setTheme } = useTheme();

  return (
    <Button
      variant="ghost"
      size="icon"
      onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
    >
      <Sun className="h-5 w-5 rotate-0 scale-100 transition-all dark:-rotate-90 dark:scale-0" />
      <Moon className="absolute h-5 w-5 rotate-90 scale-0 transition-all dark:rotate-0 dark:scale-100" />
    </Button>
  );
}
```

---

## Animations

### Tailwind Config

```typescript
// tailwind.config.ts
module.exports = {
  theme: {
    extend: {
      keyframes: {
        'slide-in': {
          '0%': { transform: 'translateX(-100%)' },
          '100%': { transform: 'translateX(0)' },
        },
        'fade-in': {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        'pulse-dot': {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0.5' },
        },
      },
      animation: {
        'slide-in': 'slide-in 0.2s ease-out',
        'fade-in': 'fade-in 0.2s ease-out',
        'pulse-dot': 'pulse-dot 2s infinite',
      },
    },
  },
};
```

### Live Tail Animation

```tsx
// New log entry animation
<div className="animate-slide-in">
  <LogRow log={log} />
</div>

// Connected status pulse
<span className="relative flex h-2 w-2">
  <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
  <span className="relative inline-flex rounded-full h-2 w-2 bg-green-500"></span>
</span>
```

---

## Accessibility

### Keyboard Navigation

- `Tab` - Navigate between interactive elements
- `Enter/Space` - Activate buttons and links
- `Escape` - Close modals and dropdowns
- `Arrow keys` - Navigate within menus

### ARIA Labels

```tsx
<Button aria-label="Toggle theme">
  <Sun className="h-5 w-5" />
</Button>

<Table aria-label="Log entries">
  <TableHeader>
    <TableRow>
      <TableHead scope="col">Timestamp</TableHead>
    </TableRow>
  </TableHeader>
</Table>
```

### Color Contrast

- Text on background: minimum 4.5:1 ratio
- Large text (18px+): minimum 3:1 ratio
- Interactive elements: visible focus indicators

### Screen Reader Support

```tsx
// Status announcements
<div role="status" aria-live="polite">
  {isConnected ? 'Connected to live stream' : 'Disconnected'}
</div>

// Loading states
<Skeleton aria-label="Loading..." />
```

---

## File Structure

```
apps/oracle/src/
├── app/
│   ├── layout.tsx
│   ├── page.tsx              # Dashboard
│   ├── logs/
│   │   └── page.tsx          # Logs Explorer
│   ├── live/
│   │   └── page.tsx          # Live Tail
│   ├── alerts/
│   │   └── page.tsx          # Alerts
│   └── settings/
│       └── page.tsx          # Settings
├── components/
│   ├── ui/                   # shadcn/ui components
│   ├── layout/
│   │   ├── header.tsx
│   │   ├── sidebar.tsx
│   │   └── mobile-nav.tsx
│   ├── dashboard/
│   │   ├── metric-card.tsx
│   │   ├── log-volume-chart.tsx
│   │   ├── error-rate-chart.tsx
│   │   └── recent-errors.tsx
│   ├── logs/
│   │   ├── log-table.tsx
│   │   ├── log-row.tsx
│   │   ├── log-detail-modal.tsx
│   │   ├── log-level-badge.tsx
│   │   └── filters/
│   │       ├── service-filter.tsx
│   │       ├── level-filter.tsx
│   │       └── time-range-picker.tsx
│   └── live/
│       ├── live-stream.tsx
│       └── connection-status.tsx
├── lib/
│   ├── api.ts                # API client
│   ├── utils.ts              # Utility functions
│   └── websocket.ts          # WebSocket client
├── hooks/
│   ├── use-logs.ts
│   ├── use-metrics.ts
│   └── use-websocket.ts
├── stores/
│   └── app-store.ts          # Zustand store
└── styles/
    └── globals.css           # Global styles
```
