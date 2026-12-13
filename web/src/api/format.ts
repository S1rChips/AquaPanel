export function fmtBytes(b: number | undefined | null, dp = 1): string {
  if (b == null || isNaN(b as number)) return '0 B';
  const n = Number(b);
  if (n === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
  const i = Math.floor(Math.log(n) / Math.log(k));
  return `${parseFloat((n / Math.pow(k, i)).toFixed(dp))} ${sizes[i]}`;
}

export function fmtBytesRate(b: number, dp = 1): string {
  return fmtBytes(b, dp) + '/s';
}

export function fmtPct(p: number, dp = 1): string {
  return `${p.toFixed(dp)}%`;
}

export function fmtDuration(s: number): string {
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ${s % 60}s`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ${m % 60}m`;
  const d = Math.floor(h / 24);
  return `${d}d ${h % 24}h`;
}

export function fmtDate(d: string | Date | null | undefined): string {
  if (!d) return '—';
  const date = typeof d === 'string' ? new Date(d) : d;
  if (isNaN(date.getTime())) return '—';
  return date.toLocaleString(undefined, { year: 'numeric', month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit' });
}

export function fmtRelative(d: string | Date | null | undefined): string {
  if (!d) return 'never';
  const date = typeof d === 'string' ? new Date(d) : d;
  const diff = (Date.now() - date.getTime()) / 1000;
  if (diff < 60) return 'just now';
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
  return `${Math.floor(diff / 86400)}d ago`;
}

export function isExpired(d: string | Date | null | undefined): boolean {
  if (!d) return false;
  const date = typeof d === 'string' ? new Date(d) : d;
  return date.getTime() < Date.now();
}

export function trafficUsedPct(up: number, down: number, total: number): number {
  if (!total || total <= 0) return 0;
  return Math.min(100, ((up + down) / total) * 100);
}

export async function copyToClipboard(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}

export function classForPercent(p: number): string {
  if (p >= 90) return 'text-red-400';
  if (p >= 70) return 'text-amber-400';
  return 'text-aqua-primary';
}
