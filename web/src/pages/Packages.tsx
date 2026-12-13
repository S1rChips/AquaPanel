import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Boxes, Plus, Edit3, Trash2, Tag } from 'lucide-react';
import { shopApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';

const empty = { name: '', description: '', price: 0, currency: 'USD', traffic_gb: 100, duration_days: 30, max_devices: 2, protocol_limit: '', inbound_ids: '', node_ids: '', enabled: true, is_promotional: false, is_renewable: true, sort_order: 0 };

export default function PackagesPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [confirm, setConfirm] = useState<null | number>(null);
  const { data: list, isLoading } = useQuery({ queryKey: ['packages'], queryFn: () => shopApi.packages() });
  const items = list?.data || [];

  const save = async (b: any) => {
    try {
      if (modal?.mode === 'create') await shopApi.createPackage(b);
      else await shopApi.updatePackage(b.id, b);
      toast('success', 'Package saved'); setModal(null); qc.invalidateQueries({ queryKey: ['packages'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Packages</h1><p className="text-sm text-aqua-muted">{items.length} package{items.length !== 1 && 's'} available</p></div>
        <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Package</button>
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Boxes className="w-8 h-8" />} title="No packages" description="Create packages that customers can purchase." /></div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {items.map((p: any) => (
            <div key={p.id} className="card p-5 flex flex-col gap-3">
              <div className="flex items-start justify-between">
                <div><div className="font-semibold text-aqua-text">{p.name}</div><div className="text-xs text-aqua-muted">{p.currency}</div></div>
                <div className="text-right"><div className="text-xl font-bold gradient-text">¥{p.price}</div></div>
              </div>
              <p className="text-xs text-aqua-muted line-clamp-2">{p.description || '—'}</p>
              <div className="flex flex-wrap gap-1.5">
                <Badge variant="aqua">{p.traffic_gb > 0 ? `${p.traffic_gb} GB` : 'Unlimited'}</Badge>
                <Badge variant="muted">{p.duration_days}d</Badge>
                <Badge variant="muted">{p.max_devices} devices</Badge>
                {p.is_promotional && <Badge variant="amber"><Tag className="w-3 h-3" /> promo</Badge>}
                {!p.enabled && <Badge variant="red">disabled</Badge>}
              </div>
              <div className="mt-auto flex gap-1">
                <button className="btn-secondary text-xs flex-1" onClick={() => setModal({ mode: 'edit', data: p })}><Edit3 className="w-3.5 h-3.5" /> Edit</button>
                <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm(p.id)}><Trash2 className="w-3.5 h-3.5" /></button>
              </div>
            </div>
          ))}
        </div>
      )}
      {modal && <PackageModal mode={modal.mode} data={modal.data} onClose={() => setModal(null)} onSave={save} />}
      <ConfirmDialog open={!!confirm} title="Delete package" message="Delete this package?" danger
        onConfirm={async () => { if (confirm) { try { await shopApi.deletePackage(confirm); toast('success', 'Deleted'); qc.invalidateQueries({ queryKey: ['packages'] }); } catch (e:any) { toast('error', e.message); } setConfirm(null); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}

const PackageModal: React.FC<any> = ({ mode, data, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data } : { ...empty });
  const upd = (p: any) => setF({ ...f, ...p });
  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Package' : 'Edit Package'} size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button><button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Name"><input className="input" value={f.name} onChange={(e) => upd({ name: e.target.value })} /></Field>
        <Field label="Price"><input type="number" step="0.01" className="input" value={f.price} onChange={(e) => upd({ price: +e.target.value })} /></Field>
        <Field label="Currency"><select className="input" value={f.currency} onChange={(e) => upd({ currency: e.target.value })}><option>USD</option><option>EUR</option><option>CNY</option><option>IRR</option></select></Field>
        <Field label="Traffic (GB, 0=∞)"><input type="number" className="input" value={f.traffic_gb} onChange={(e) => upd({ traffic_gb: +e.target.value })} /></Field>
        <Field label="Duration (days)"><input type="number" className="input" value={f.duration_days} onChange={(e) => upd({ duration_days: +e.target.value })} /></Field>
        <Field label="Max devices"><input type="number" className="input" value={f.max_devices} onChange={(e) => upd({ max_devices: +e.target.value })} /></Field>
        <Field label="Protocol limit (optional)"><input className="input" value={f.protocol_limit} onChange={(e) => upd({ protocol_limit: e.target.value })} placeholder="vless" /></Field>
        <Field label="Sort order"><input type="number" className="input" value={f.sort_order} onChange={(e) => upd({ sort_order: +e.target.value })} /></Field>
        <div className="col-span-2"><Field label="Inbound IDs (comma)"><input className="input" value={f.inbound_ids} onChange={(e) => upd({ inbound_ids: e.target.value })} /></Field></div>
        <div className="col-span-2"><Field label="Description"><textarea className="input min-h-20" value={f.description} onChange={(e) => upd({ description: e.target.value })} /></Field></div>
        <label className="flex items-center gap-3 text-sm text-aqua-text"><Toggle checked={f.enabled} onChange={(v) => upd({ enabled: v })} /> Enabled</label>
        <label className="flex items-center gap-3 text-sm text-aqua-text"><Toggle checked={f.is_promotional} onChange={(v) => upd({ is_promotional: v })} /> Promotional</label>
        <label className="flex items-center gap-3 text-sm text-aqua-text"><Toggle checked={f.is_renewable} onChange={(v) => upd({ is_renewable: v })} /> Renewable</label>
      </div>
    </Modal>
  );
};
