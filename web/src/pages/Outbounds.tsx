import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Plus, Search, Globe, QrCode, Edit3, Trash2, Power, Download, Upload, Copy,
  ArrowUpDown, ExternalLink, Lock, Unlock
} from 'lucide-react';
import { outboundApi, inboundApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Toggle, Select } from '../components/ui';
import { useToast } from '../components/Toast';

const empty = {
  tag: '', protocol: 'freedom', remark: '', enable: true,
  settings: '{}', stream_settings: '{}',
};

export default function OutboundsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [search, setSearch] = useState('');
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [selected, setSelected] = useState<number[]>([]);
  const [confirm, setConfirm] = useState<null | { action: () => Promise<any>; title: string; msg: string; danger?: boolean }>(null);

  const { data: list, isLoading } = useQuery({
    queryKey: ['outbounds', search],
    queryFn: () => outboundApi.list(),
  });
  const { data: inbounds } = useQuery({ queryKey: ['inbounds-for-outbounds'], queryFn: () => inboundApi.list() });

  const items = list?.data || [];
  const inboundTags = inbounds?.data?.map((i: any) => i.tag).filter(Boolean) || [];

  const toggleSel = (id: number) => setSelected((s) => s.includes(id) ? s.filter((x) => x !== id) : [...s, id]);
  const bulk = async (op: string) => {
    if (selected.length === 0) return;
    try {
      await outboundApi.bulk(selected, op);
      toast('success', `Bulk ${op} done`);
      setSelected([]);
      qc.invalidateQueries({ queryKey: ['outbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const save = async (body: any) => {
    try {
      if (modal?.mode === 'create') await outboundApi.create(body);
      else await outboundApi.update(body.id, body);
      toast('success', 'Outbound saved');
      setModal(null);
      qc.invalidateQueries({ queryKey: ['outbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const del = async (id: number) => {
    try {
      await outboundApi.delete(id);
      toast('success', 'Outbound deleted');
      qc.invalidateQueries({ queryKey: ['outbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const protocols = [
    { value: 'freedom', label: 'Freedom (Direct)', desc: 'Direct connection, no proxy' },
    { value: 'blackhole', label: 'Blackhole', desc: 'Drop all traffic' },
    { value: 'socks', label: 'SOCKS', desc: 'SOCKS5 proxy' },
    { value: 'http', label: 'HTTP', desc: 'HTTP proxy' },
    { value: 'wireguard', label: 'WireGuard', desc: 'WireGuard tunnel' },
  ];

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-aqua-text">Outbounds</h1>
          <p className="text-sm text-aqua-muted">{items.length} outbound{items.length !== 1 && 's'} configured</p>
        </div>
        <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Outbound</button>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-64">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
          <input className="input pl-10" placeholder="Search tag, protocol, remark…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </div>
        {selected.length > 0 && (
          <div className="flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated px-3 py-1.5 text-sm">
            <span className="text-aqua-muted">{selected.length} selected</span>
            <button className="btn-ghost text-xs" onClick={() => bulk('enable')}>Enable</button>
            <button className="btn-ghost text-xs" onClick={() => bulk('disable')}>Disable</button>
            <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm({ action: () => outboundApi.bulk(selected, 'delete'), title: 'Delete outbounds', msg: `Delete ${selected.length} outbound(s)?`, danger: true })}>Delete</button>
          </div>
        )}
      </div>

      {isLoading ? (
        <div className="flex justify-center py-12"><Spinner className="w-6 h-6 text-aqua-primary" /></div>
      ) : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Globe className="w-8 h-8" />} title="No outbounds yet"
          description="Create outbounds to route traffic through proxies, tunnels, or drop unwanted connections."
          action={<button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Outbound</button>} /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="border-b border-aqua-border bg-aqua-bg/40">
                <tr>
                  <th className="table-th w-10"><input type="checkbox" className="accent-aqua-primary"
                    checked={selected.length === items.length && items.length > 0}
                    onChange={(e) => setSelected(e.target.checked ? items.map((i: any) => i.id) : [])} /></th>
                  <th className="table-th">Tag</th>
                  <th className="table-th">Protocol</th>
                  <th className="table-th">Remark</th>
                  <th className="table-th">Stream Settings</th>
                  <th className="table-th">Status</th>
                  <th className="table-th text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {items.map((ob: any) => (
                  <tr key={ob.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                    <td className="table-td"><input type="checkbox" className="accent-aqua-primary" checked={selected.includes(ob.id)} onChange={() => toggleSel(ob.id)} /></td>
                    <td className="table-td">
                      <div className="font-medium text-aqua-text font-mono">{ob.tag || '—'}</div>
                    </td>
                    <td className="table-td"><Badge variant="aqua">{ob.protocol}</Badge></td>
                    <td className="table-td text-aqua-muted text-sm">{ob.remark || '—'}</td>
                    <td className="table-td">
                      <Badge variant={ob.stream_settings && ob.stream_settings !== '{}' ? 'green' : 'muted'}>
                        {ob.stream_settings && ob.stream_settings !== '{}' ? 'Configured' : 'None'}
                      </Badge>
                    </td>
                    <td className="table-td">
                      {ob.enable ? <Badge variant="green">enabled</Badge> : <Badge variant="muted">disabled</Badge>}
                    </td>
                    <td className="table-td">
                      <div className="flex justify-end gap-1">
                        <button title="Toggle" onClick={async () => { await outboundApi.toggle(ob.id); qc.invalidateQueries({ queryKey: ['outbounds'] }); }} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text">
                          <Power className="w-4 h-4" />
                        </button>
                        <button title="Edit" onClick={() => setModal({ mode: 'edit', data: ob })} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text">
                          <Edit3 className="w-4 h-4" />
                        </button>
                        <button title="Delete" danger onClick={() => setConfirm({ action: () => del(ob.id), title: 'Delete outbound', msg: `Delete "${ob.tag}"?`, danger: true })} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-red-300">
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {modal && <OutboundModal mode={modal.mode} data={modal.data} inboundTags={inboundTags} protocols={protocols} onClose={() => setModal(null)} onSave={save} />}
      <ConfirmDialog
        open={!!confirm}
        title={confirm?.title || ''}
        message={confirm?.msg || ''}
        danger={confirm?.danger}
        confirmText="Delete"
        onConfirm={async () => { if (confirm) { await confirm.action(); setConfirm(null); qc.invalidateQueries({ queryKey: ['outbounds'] }); } }}
        onCancel={() => setConfirm(null)} />
    </div>
  );
}

const OutboundModal: React.FC<{ mode: 'create' | 'edit'; data?: any; inboundTags: string[]; protocols: any[]; onClose: () => void; onSave: (b: any) => void }> = ({ mode, data, inboundTags, protocols, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data } : { ...empty });

  const upd = (p: any) => setF({ ...f, ...p });

  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Outbound' : 'Edit Outbound'} size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button>
        <button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Tag"><input className="input" value={f.tag} onChange={(e) => upd({ tag: e.target.value })} placeholder="e.g., proxy-us, warp, direct" /></Field>
        <Field label="Protocol">
          <Select options={protocols.map(p => ({ value: p.value, label: p.label }))} value={f.protocol} onChange={(e) => upd({ protocol: e.target.value })} />
        </Field>
        <Field label="Remark"><input className="input" value={f.remark} onChange={(e) => upd({ remark: e.target.value })} placeholder="Description" /></Field>
      </div>

      <div className="mt-5 rounded-xl border border-aqua-border bg-aqua-bg/30 p-4">
        <div className="mb-3 text-xs font-semibold uppercase tracking-wider text-aqua-muted">Settings (JSON)</div>
        <Field label="Protocol Settings">
          <textarea className="input min-h-32 font-mono text-xs" placeholder='{"servers": [{"address": "1.2.3.4", "port": 1080, "users": [{"user": "u", "pass": "p"}]}]}' value={f.settings} onChange={(e) => upd({ settings: e.target.value })} />
        </Field>
      </div>

      <div className="mt-5 rounded-xl border border-aqua-border bg-aqua-bg/30 p-4">
        <div className="mb-3 text-xs font-semibold uppercase tracking-wider text-aqua-muted">Stream Settings (JSON)</div>
        <Field label="Stream Settings">
          <textarea className="input min-h-32 font-mono text-xs" placeholder='{"network": "tcp", "security": "none"}' value={f.stream_settings} onChange={(e) => upd({ stream_settings: e.target.value })} />
        </Field>
      </div>
    </Modal>
  );
};