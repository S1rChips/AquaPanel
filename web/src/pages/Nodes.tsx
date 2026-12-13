import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Globe, Plus, Edit3, Trash2, Cpu, MemoryStick, HardDrive, Wifi } from 'lucide-react';
import { nodeApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtBytes, fmtPct, fmtRelative } from '../api/format';

const empty = { name: '', address: '', port: 8443, role: 'node', location: '', enabled: true, api_key: '' };

export default function NodesPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [confirm, setConfirm] = useState<null | number>(null);
  const { data: list, isLoading } = useQuery({ queryKey: ['nodes'], queryFn: () => nodeApi.list(), refetchInterval: 15000 });
  const items = list?.data || [];

  const save = async (b: any) => {
    try {
      if (modal?.mode === 'create') await nodeApi.create(b);
      else await nodeApi.update(b.id, b);
      toast('success', 'Node saved'); setModal(null); qc.invalidateQueries({ queryKey: ['nodes'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Nodes</h1><p className="text-sm text-aqua-muted">Multi-server management with TLS-secured communication</p></div>
        <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> Add Node</button>
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Globe className="w-8 h-8" />} title="No nodes" description="Add remote nodes to manage a multi-server cluster." /></div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {items.map((n: any) => (
            <div key={n.id} className="card p-5">
              <div className="flex items-start justify-between">
                <div className="flex items-center gap-3">
                  <div className="rounded-xl bg-aqua-primary/10 p-2.5 text-aqua-primary"><Globe className="w-5 h-5" /></div>
                  <div><div className="font-semibold text-aqua-text">{n.name}</div><div className="text-xs text-aqua-muted">{n.address}:{n.port}</div></div>
                </div>
                <Badge variant={n.status === 'online' ? 'green' : 'muted'}>{n.status}</Badge>
              </div>
              <div className="mt-4 grid grid-cols-2 gap-3 text-xs">
                <Metric icon={<Cpu className="w-3.5 h-3.5" />} label="CPU" value={fmtPct(n.cpu || 0)} />
                <Metric icon={<MemoryStick className="w-3.5 h-3.5" />} label="RAM" value={fmtPct(n.ram || 0)} />
                <Metric icon={<HardDrive className="w-3.5 h-3.5" />} label="Disk" value={fmtPct(n.disk || 0)} />
                <Metric icon={<Wifi className="w-3.5 h-3.5" />} label="Xray" value={n.xray_running ? 'running' : 'stopped'} />
              </div>
              <div className="mt-3 text-xs text-aqua-muted">Last seen: {fmtRelative(n.last_seen)}</div>
              <div className="mt-3 flex gap-1">
                <button className="btn-secondary text-xs flex-1" onClick={() => setModal({ mode: 'edit', data: n })}><Edit3 className="w-3.5 h-3.5" /> Edit</button>
                <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm(n.id)}><Trash2 className="w-3.5 h-3.5" /></button>
              </div>
            </div>
          ))}
        </div>
      )}
      {modal && <NodeModal mode={modal.mode} data={modal.data} onClose={() => setModal(null)} onSave={save} />}
      <ConfirmDialog open={!!confirm} title="Remove node" message="Remove this node from the cluster?" danger
        onConfirm={async () => { if (confirm) { try { await nodeApi.delete(confirm); toast('success', 'Removed'); qc.invalidateQueries({ queryKey: ['nodes'] }); } catch (e:any) { toast('error', e.message); } setConfirm(null); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}

const Metric: React.FC<{ icon: React.ReactNode; label: string; value: string }> = ({ icon, label, value }) => (
  <div className="flex items-center gap-2 text-aqua-muted"><span className="text-aqua-primary">{icon}</span>{label}: <span className="text-aqua-text">{value}</span></div>
);

const NodeModal: React.FC<any> = ({ mode, data, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data, api_key: '' } : { ...empty });
  const upd = (p: any) => setF({ ...f, ...p });
  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'Add Node' : 'Edit Node'} size="md"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button><button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Name"><input className="input" value={f.name} onChange={(e) => upd({ name: e.target.value })} /></Field>
        <Field label="Location"><input className="input" value={f.location} onChange={(e) => upd({ location: e.target.value })} /></Field>
        <Field label="Address"><input className="input" value={f.address} onChange={(e) => upd({ address: e.target.value })} /></Field>
        <Field label="Port"><input type="number" className="input" value={f.port} onChange={(e) => upd({ port: +e.target.value })} /></Field>
        <Field label="Role"><select className="input" value={f.role} onChange={(e) => upd({ role: e.target.value })}><option value="node">node</option><option value="master">master</option></select></Field>
        <Field label="API Key" hint={mode === 'edit' ? 'Leave blank to keep current key' : 'Auto-generated if blank'}><input className="input font-mono text-xs" value={f.api_key} onChange={(e) => upd({ api_key: e.target.value })} /></Field>
        <label className="col-span-2 flex items-center gap-3 text-sm text-aqua-text"><Toggle checked={f.enabled} onChange={(v) => upd({ enabled: v })} /> Enabled</label>
      </div>
    </Modal>
  );
};
