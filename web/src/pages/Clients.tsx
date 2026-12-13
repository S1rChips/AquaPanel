import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Plus, Search, Users, Edit3, Trash2, Power, QrCode, Copy, RefreshCw, Clock, Eye, EyeOff
} from 'lucide-react';
import { clientApi, inboundApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtBytes, fmtDate, fmtRelative, isExpired, trafficUsedPct, classForPercent } from '../api/format';
import { getToken } from '../api/client';

const empty = {
  email: '', name: '', description: '', uuid: '', password: '', method: 'aes-256-gcm',
  flow: '', enable: true, total_gb: 0, expiry_time: '', limit_ip: 0, tags: '', group: '', reset_day: 0,
};

export default function ClientsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [inboundId, setInboundId] = useState('');
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any; inboundId?: number }>(null);
  const [qr, setQr] = useState<null | { id: number; name: string }>(null);
  const [detail, setDetail] = useState<null | any>(null);
  const [selected, setSelected] = useState<number[]>([]);
  const [confirm, setConfirm] = useState<null | { action: () => Promise<any>; title: string; msg: string; danger?: boolean }>(null);

  const params: Record<string, string> = {};
  if (search) params.search = search;
  if (status) params.status = status;
  if (inboundId) params.inbound_id = inboundId;

  const { data: list, isLoading } = useQuery({ queryKey: ['clients', params], queryFn: () => clientApi.list(params) });
  const { data: inbounds } = useQuery({ queryKey: ['inbounds-all'], queryFn: () => inboundApi.list() });
  const items = list?.data || [];

  const bulk = async (op: string) => {
    if (!selected.length) return;
    try { await clientApi.bulk(selected, op); toast('success', `Bulk ${op} done`); setSelected([]); qc.invalidateQueries({ queryKey: ['clients'] }); }
    catch (e: any) { toast('error', e.message); }
  };

  const save = async (b: any) => {
    try {
      if (modal?.mode === 'create') await clientApi.create(modal.inboundId!, b);
      else await clientApi.update(b.id, b);
      toast('success', 'Client saved'); setModal(null); qc.invalidateQueries({ queryKey: ['clients'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-aqua-text">Clients</h1>
          <p className="text-sm text-aqua-muted">{items.length} client{items.length !== 1 && 's'}</p>
        </div>
        <button className="btn-primary" onClick={() => { if (!inbounds?.data?.length) { toast('info', 'Create an inbound first'); return; } setModal({ mode: 'create', inboundId: inbounds.data[0].id }); }}>
          <Plus className="w-4 h-4" /> New Client
        </button>
      </div>

      <div className="flex flex-wrap gap-3">
        <div className="relative flex-1 min-w-56">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
          <input className="input pl-10" placeholder="Search email, name or UUID…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </div>
        <select className="input w-auto" value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">All status</option><option value="active">Active</option><option value="disabled">Disabled</option><option value="expired">Expired</option>
        </select>
        <select className="input w-auto" value={inboundId} onChange={(e) => setInboundId(e.target.value)}>
          <option value="">All inbounds</option>
          {(inbounds?.data || []).map((i: any) => <option key={i.id} value={i.id}>{i.remark}</option>)}
        </select>
        {selected.length > 0 && (
          <div className="flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated px-3 py-1.5 text-sm">
            <span className="text-aqua-muted">{selected.length}</span>
            <button className="btn-ghost text-xs" onClick={() => bulk('enable')}>Enable</button>
            <button className="btn-ghost text-xs" onClick={() => bulk('disable')}>Disable</button>
            <button className="btn-ghost text-xs" onClick={() => bulk('reset_traffic')}>Reset traffic</button>
            <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm({ action: () => clientApi.bulk(selected, 'delete'), title: 'Delete clients', msg: `Delete ${selected.length} client(s)?`, danger: true })}>Delete</button>
          </div>
        )}
      </div>

      {isLoading ? <div className="flex justify-center py-12"><Spinner className="w-6 h-6 text-aqua-primary" /></div>
        : items.length === 0 ? (
          <div className="card"><EmptyState icon={<Users className="w-8 h-8" />} title="No clients" description="Create a client to generate VPN credentials." /></div>
        ) : (
          <div className="card overflow-hidden">
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead className="border-b border-aqua-border bg-aqua-bg/40">
                  <tr>
                    <th className="table-th w-10"><input type="checkbox" className="accent-aqua-primary" checked={selected.length === items.length && items.length > 0} onChange={(e) => setSelected(e.target.checked ? items.map((i:any) => i.id) : [])} /></th>
                    <th className="table-th">Email / Name</th>
                    <th className="table-th">Inbound</th>
                    <th className="table-th">Traffic</th>
                    <th className="table-th">Expiry</th>
                    <th className="table-th">Status</th>
                    <th className="table-th">Last seen</th>
                    <th className="table-th text-right">Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((c: any) => {
                    const pct = trafficUsedPct(c.up, c.down, c.total_gb);
                    const exp = isExpired(c.expiry_time);
                    return (
                      <tr key={c.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                        <td className="table-td"><input type="checkbox" className="accent-aqua-primary" checked={selected.includes(c.id)} onChange={() => setSelected((s) => s.includes(c.id) ? s.filter((x) => x !== c.id) : [...s, c.id])} /></td>
                        <td className="table-td">
                          <div className="font-medium text-aqua-text">{c.name || c.email || '—'}</div>
                          <div className="text-xs text-aqua-muted">{c.email}</div>
                        </td>
                        <td className="table-td text-aqua-muted">#{c.inbound_id}</td>
                        <td className="table-td">
                          <div className="text-xs text-aqua-muted">{fmtBytes(c.up + c.down)} {c.total_gb > 0 && `/ ${fmtBytes(c.total_gb)}`}</div>
                          {c.total_gb > 0 && (
                            <div className="mt-1 h-1 w-20 overflow-hidden rounded-full bg-aqua-elevated">
                              <div className={`h-full ${pct >= 90 ? 'bg-red-400' : pct >= 70 ? 'bg-amber-400' : 'bg-aqua-primary'}`} style={{ width: `${pct}%` }} />
                            </div>
                          )}
                        </td>
                        <td className="table-td text-xs">{c.expiry_time ? <span className={exp ? 'text-red-300' : 'text-aqua-text'}>{fmtDate(c.expiry_time)}</span> : <span className="text-aqua-muted">∞</span>}</td>
                        <td className="table-td">
                          {!c.enable ? <Badge variant="muted">disabled</Badge> : exp ? <Badge variant="red">expired</Badge> : <Badge variant="green">active</Badge>}
                        </td>
                        <td className="table-td text-xs text-aqua-muted">{fmtRelative(c.last_online)}</td>
                        <td className="table-td">
                          <div className="flex justify-end gap-1">
                            <IconBtn title="Toggle" onClick={async () => { await clientApi.toggle(c.id); qc.invalidateQueries({ queryKey: ['clients'] }); }}><Power className="w-4 h-4" /></IconBtn>
                            <IconBtn title="Details" onClick={() => setDetail(c.id)}><Eye className="w-4 h-4" /></IconBtn>
                            <IconBtn title="QR" onClick={() => setQr({ id: c.id, name: c.name || c.email })}><QrCode className="w-4 h-4" /></IconBtn>
                            <IconBtn title="Edit" onClick={() => setModal({ mode: 'edit', data: c })}><Edit3 className="w-4 h-4" /></IconBtn>
                            <IconBtn title="Delete" danger onClick={() => setConfirm({ action: () => clientApi.delete(c.id), title: 'Delete client', msg: `Delete "${c.name || c.email}"?`, danger: true })}><Trash2 className="w-4 h-4" /></IconBtn>
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </div>
        )}

      {modal && <ClientModal mode={modal.mode} data={modal.data} inboundId={modal.inboundId} inbounds={inbounds?.data || []} onClose={() => setModal(null)} onSave={save} />}
      {qr && <ClientQRModal id={qr.id} name={qr.name} onClose={() => setQr(null)} />}
      {detail && <ClientDetailModal id={detail} onClose={() => setDetail(null)} onEdit={(c) => { setDetail(null); setModal({ mode: 'edit', data: c }); }} />}

      <ConfirmDialog open={!!confirm} title={confirm?.title || ''} message={confirm?.msg || ''} danger={confirm?.danger} confirmText="Delete"
        onConfirm={async () => { if (confirm) { await confirm.action(); setConfirm(null); qc.invalidateQueries({ queryKey: ['clients'] }); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}

const IconBtn: React.FC<{ title: string; onClick: () => void; children: React.ReactNode; danger?: boolean }> = ({ title, onClick, children, danger }) => (
  <button title={title} onClick={onClick} className={`rounded-lg p-2 hover:bg-aqua-elevated ${danger ? 'text-aqua-muted hover:text-red-300' : 'text-aqua-muted hover:text-aqua-text'}`}>{children}</button>
);

const ClientModal: React.FC<any> = ({ mode, data, inboundId, inbounds, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data, expiry_time: data?.expiry_time ? data.expiry_time.slice(0, 16) : '' } : { ...empty, inbound_id: inboundId });
  const upd = (p: any) => setF({ ...f, ...p });
  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Client' : 'Edit Client'} size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button><button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Inbound">
          <select className="input" value={f.inbound_id} onChange={(e) => upd({ inbound_id: +e.target.value })} disabled={mode === 'edit'}>
            {inbounds.map((i: any) => <option key={i.id} value={i.id}>{i.remark} ({i.protocol})</option>)}
          </select>
        </Field>
        <Field label="Email"><input className="input" value={f.email} onChange={(e) => upd({ email: e.target.value })} /></Field>
        <Field label="Name"><input className="input" value={f.name} onChange={(e) => upd({ name: e.target.value })} /></Field>
        <Field label="Description"><input className="input" value={f.description} onChange={(e) => upd({ description: e.target.value })} /></Field>
        <Field label="UUID" hint="Auto-generated if empty"><input className="input font-mono text-xs" value={f.uuid} onChange={(e) => upd({ uuid: e.target.value })} /></Field>
        <Field label="Flow"><select className="input" value={f.flow} onChange={(e) => upd({ flow: e.target.value })}><option value="">none</option><option value="xtls-rprx-vision">xtls-rprx-vision</option></select></Field>
        <Field label="Total (GB, 0=∞)"><input type="number" className="input" value={f.total_gb} onChange={(e) => upd({ total_gb: +e.target.value })} /></Field>
        <Field label="Expiry"><input type="datetime-local" className="input" value={f.expiry_time} onChange={(e) => upd({ expiry_time: e.target.value })} /></Field>
        <Field label="IP Limit"><input type="number" className="input" value={f.limit_ip} onChange={(e) => upd({ limit_ip: +e.target.value })} /></Field>
        <Field label="Tags (comma)"><input className="input" value={f.tags} onChange={(e) => upd({ tags: e.target.value })} /></Field>
        <Field label="Group"><input className="input" value={f.group} onChange={(e) => upd({ group: e.target.value })} /></Field>
        <Field label="Reset day (monthly)"><input type="number" className="input" value={f.reset_day} onChange={(e) => upd({ reset_day: +e.target.value })} /></Field>
      </div>
      <div className="mt-4 flex items-center gap-3">
        <Toggle checked={f.enable} onChange={(v) => upd({ enable: v })} />
        <span className="text-sm text-aqua-text">Enabled</span>
      </div>
    </Modal>
  );
};

const ClientQRModal: React.FC<{ id: number; name: string; onClose: () => void }> = ({ id, name, onClose }) => {
  const [src, setSrc] = useState('');
  const [link, setLink] = useState('');
  React.useEffect(() => {
    fetch(`/api/clients/${id}/qr`, { headers: { Authorization: `Bearer ${getToken()}` } }).then((r) => r.blob()).then((b) => setSrc(URL.createObjectURL(b)));
    clientApi.link(id).then((r) => setLink(r.data.link));
  }, [id]);
  return (
    <Modal open onClose={onClose} title={`QR · ${name}`} size="sm">
      <div className="flex flex-col items-center gap-3">
        {src ? <img src={src} alt="qr" className="rounded-xl bg-white p-3" /> : <Spinner className="w-6 h-6 text-aqua-primary" />}
        {link && <div className="w-full"><div className="text-xs text-aqua-muted mb-1">Share link</div><div className="flex gap-2"><input className="input text-xs font-mono" readOnly value={link} /><button className="btn-secondary" onClick={() => navigator.clipboard.writeText(link)}><Copy className="w-3.5 h-3.5" /></button></div></div>}
      </div>
    </Modal>
  );
};

const ClientDetailModal: React.FC<{ id: number; onClose: () => void; onEdit: (c: any) => void }> = ({ id, onClose, onEdit }) => {
  const { data, isLoading } = useQuery({ queryKey: ['client', id], queryFn: () => clientApi.get(id) });
  const [preview, setPreview] = useState<any>(null);
  React.useEffect(() => { clientApi.preview(id).then((r) => setPreview(r.data)).catch(() => {}); }, [id]);
  const c = data?.data?.client;
  const inb = data?.data?.inbound;
  const pct = c ? trafficUsedPct(c.up, c.down, c.total_gb) : 0;
  return (
    <Modal open onClose={onClose} title="Client Details" size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Close</button>{c && <button className="btn-primary" onClick={() => onEdit(c)}>Edit</button>}</>}>
      {isLoading || !c ? <Spinner className="w-6 h-6 text-aqua-primary" /> : (
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-3 text-sm">
            <Detail label="Email" value={c.email} />
            <Detail label="Name" value={c.name} />
            <Detail label="UUID" value={c.uuid} mono />
            <Detail label="Inbound" value={`${inb?.remark} (${inb?.protocol})`} />
            <Detail label="Traffic used" value={`${fmtBytes(c.up + c.down)} / ${c.total_gb > 0 ? fmtBytes(c.total_gb) : '∞'}`} />
            <Detail label="Expiry" value={c.expiry_time ? fmtDate(c.expiry_time) : '∞'} />
            <Detail label="Sub URL" value={data.data.sub_url} mono />
            <Detail label="Sub accesses" value={String(c.sub_access_count || 0)} />
          </div>
          <div>
            <div className="text-xs text-aqua-muted mb-1">Traffic used</div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-aqua-elevated">
              <div className={`h-full ${pct >= 90 ? 'bg-red-400' : pct >= 70 ? 'bg-amber-400' : 'bg-aqua-primary'}`} style={{ width: `${pct}%` }} />
            </div>
          </div>
          {preview && (
            <div>
              <div className="text-xs text-aqua-muted mb-1">Share link</div>
              <div className="flex gap-2"><input className="input text-xs font-mono" readOnly value={preview.link} /><button className="btn-secondary" onClick={() => navigator.clipboard.writeText(preview.link)}><Copy className="w-3.5 h-3.5" /></button></div>
            </div>
          )}
        </div>
      )}
    </Modal>
  );
};

const Detail: React.FC<{ label: string; value: React.ReactNode; mono?: boolean }> = ({ label, value, mono }) => (
  <div><div className="text-xs text-aqua-muted">{label}</div><div className={`text-sm text-aqua-text ${mono ? 'font-mono break-all' : ''}`}>{value || '—'}</div></div>
);
