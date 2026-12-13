import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ScrollText, Search } from 'lucide-react';
import { logApi } from '../api/client';
import { Badge, EmptyState, Spinner } from '../components/ui';
import { fmtDate } from '../api/format';

export default function LogsPage() {
  const [category, setCategory] = useState('');
  const [level, setLevel] = useState('');
  const params: Record<string, string> = {};
  if (category) params.category = category;
  if (level) params.level = level;
  const { data, isLoading } = useQuery({ queryKey: ['logs', params], queryFn: () => logApi.list(params) });
  const items = data?.data || [];
  const levelVariant = (l: string) => ({ error: 'red', warn: 'amber', info: 'aqua', debug: 'muted' } as any)[l?.toLowerCase()] || 'muted';

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Logs</h1><p className="text-sm text-aqua-muted">Application, Xray, payment and admin activity logs</p></div>
        <div className="flex gap-2">
          <select className="input w-auto" value={category} onChange={(e) => setCategory(e.target.value)}>
            <option value="">All categories</option><option value="auth">auth</option><option value="xray">xray</option>
            <option value="payment">payment</option><option value="bot">bot</option><option value="node">node</option><option value="system">system</option>
          </select>
          <select className="input w-auto" value={level} onChange={(e) => setLevel(e.target.value)}>
            <option value="">All levels</option><option value="error">error</option><option value="warn">warn</option><option value="info">info</option><option value="debug">debug</option>
          </select>
        </div>
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<ScrollText className="w-8 h-8" />} title="No logs" description="Logs will appear here as the system runs." /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto"><table className="w-full">
            <thead className="border-b border-aqua-border bg-aqua-bg/40"><tr>
              <th className="table-th">Time</th><th className="table-th">Level</th><th className="table-th">Category</th><th className="table-th">Message</th><th className="table-th">IP</th>
            </tr></thead>
            <tbody>
              {items.map((l: any) => (
                <tr key={l.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                  <td className="table-td text-xs text-aqua-muted whitespace-nowrap">{fmtDate(l.created_at)}</td>
                  <td className="table-td"><Badge variant={levelVariant(l.level)}>{l.level}</Badge></td>
                  <td className="table-td text-aqua-muted">{l.category}</td>
                  <td className="table-td text-sm">{l.message}</td>
                  <td className="table-td text-xs text-aqua-muted font-mono">{l.ip || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table></div>
        </div>
      )}
    </div>
  );
}
