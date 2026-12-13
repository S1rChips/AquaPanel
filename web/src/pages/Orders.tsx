import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { CreditCard, CheckCircle2, XCircle, Clock } from 'lucide-react';
import { shopApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Modal, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDate, fmtRelative } from '../api/format';

export default function OrdersPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [filter, setFilter] = useState('');
  const [confirm, setConfirm] = useState<null | { id: number; op: 'verify' | 'reject' }>(null);
  const { data: list, isLoading } = useQuery({ queryKey: ['orders'], queryFn: () => shopApi.orders() });
  const { data: pays } = useQuery({ queryKey: ['payments'], queryFn: () => shopApi.payments() });
  const items = (list?.data || []).filter((o: any) => !filter || o.status === filter);

  const doAct = async () => {
    if (!confirm) return;
    try {
      if (confirm.op === 'verify') await shopApi.verifyOrder(confirm.id);
      else await shopApi.rejectOrder(confirm.id);
      toast('success', `Order ${confirm.op === 'verify' ? 'verified & delivered' : 'rejected'}`);
      qc.invalidateQueries({ queryKey: ['orders'] });
    } catch (e: any) { toast('error', e.message); }
    setConfirm(null);
  };

  const statusBadge = (s: string) => {
    if (s === 'paid') return <Badge variant="green"><CheckCircle2 className="w-3 h-3" /> {s}</Badge>;
    if (s === 'rejected') return <Badge variant="red"><XCircle className="w-3 h-3" /> {s}</Badge>;
    return <Badge variant="amber"><Clock className="w-3 h-3" /> {s}</Badge>;
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Orders</h1><p className="text-sm text-aqua-muted">Manual verification workflow with automatic delivery</p></div>
        <select className="input w-auto" value={filter} onChange={(e) => setFilter(e.target.value)}>
          <option value="">All</option><option value="pending">Pending</option><option value="paid">Paid</option><option value="rejected">Rejected</option>
        </select>
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<CreditCard className="w-8 h-8" />} title="No orders" description="Orders placed via the Telegram bot will appear here." /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto"><table className="w-full">
            <thead className="border-b border-aqua-border bg-aqua-bg/40"><tr>
              <th className="table-th">Invoice</th><th className="table-th">Package</th><th className="table-th">Amount</th>
              <th className="table-th">Method</th><th className="table-th">Status</th><th className="table-th">Created</th><th className="table-th text-right">Actions</th>
            </tr></thead>
            <tbody>
              {items.map((o: any) => (
                <tr key={o.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                  <td className="table-td font-mono text-xs">{o.invoice_code}</td>
                  <td className="table-td">#{o.package_id}</td>
                  <td className="table-td font-medium">{o.currency} {o.amount}</td>
                  <td className="table-td text-aqua-muted">{o.payment_method || '—'}</td>
                  <td className="table-td">{statusBadge(o.status)}</td>
                  <td className="table-td text-xs text-aqua-muted">{fmtRelative(o.created_at)}</td>
                  <td className="table-td">
                    <div className="flex justify-end gap-1">
                      {o.status === 'pending' && <>
                        <button className="btn-secondary text-xs" onClick={() => setConfirm({ id: o.id, op: 'verify' })}><CheckCircle2 className="w-3.5 h-3.5" /> Verify & Deliver</button>
                        <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm({ id: o.id, op: 'reject' })}><XCircle className="w-3.5 h-3.5" /></button>
                      </>}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table></div>
        </div>
      )}
      <ConfirmDialog open={!!confirm} title={confirm?.op === 'verify' ? 'Verify order?' : 'Reject order?'}
        message={confirm?.op === 'verify' ? 'On approval, the VPN subscription will be automatically created/renewed and delivered to the customer.' : 'The order will be marked as rejected.'}
        danger={confirm?.op === 'reject'} confirmText={confirm?.op === 'verify' ? 'Verify & Deliver' : 'Reject'}
        onConfirm={doAct} onCancel={() => setConfirm(null)} />
    </div>
  );
}
