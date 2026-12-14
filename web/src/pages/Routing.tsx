import React, { useState, useEffect } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Plus, Search, ArrowUpDown, Edit3, Trash2, Power, GripVertical, ChevronUp, ChevronDown,
  Globe, Shield, Network, Link2, Filter, AlertTriangle
} from 'lucide-react';
import { routingApi, inboundApi, outboundApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Select, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';

const empty = {
  type: 'field', inbound_tags: '', outbound_tag: 'direct', domain: '', ip: '', port: '', protocol: '',
  network: '', source_ip: '', source_port: '', remark: '', enable: true, priority: 0,
};

export default function RoutingPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [search, setSearch] = useState('');
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [selected, setSelected] = useState<number[]>([]);
  const [confirm, setConfirm] = useState<null | { action: () => Promise<any>; title: string; msg: string; danger?: boolean }>(null);
  const [dragging, setDragging] = useState<null | number>(null);
  const [dragOver, setDragOver] = useState<null | number>(null);

  const { data: list, isLoading } = useQuery({
    queryKey: ['routing-rules', search],
    queryFn: () => routingApi.list(),
  });
  const { data: inbounds } = useQuery({ queryKey: ['inbounds-for-routing'], queryFn: () => inboundApi.list() });
  const { data: outbounds } = useQuery({ queryKey: ['outbounds-for-routing'], queryFn: () => outboundApi.list() });

  const items = list?.data || [];
  const inboundTags = inbounds?.data?.map((i: any) => i.tag).filter(Boolean) || [];
  const outboundTags = outbounds?.data?.map((o: any) => o.tag).filter(Boolean) || [];

  // Add default outbounds
  const allOutboundTags = [...new Set([...outboundTags, 'direct', 'block', 'api'])];

  const types = [
    { value: 'field', label: 'Field', desc: 'Match by domain, IP, port, protocol, network' },
    { value: 'chinaip', label: 'China IP', desc: 'Match Chinese IP ranges (geoip:cn)' },
    { value: 'chinasites', label: 'China Sites', desc: 'Match Chinese domains (geosite:cn)' },
  ];

  const toggleSel = (id: number) => setSelected((s) => s.includes(id) ? s.filter((x) => x !== id) : [...s, id]);
  const bulk = async (op: string) => {
    if (selected.length === 0) return;
    try {
      await routingApi.bulk(selected, op);
      toast('success', `Bulk ${op} done`);
      setSelected([]);
      qc.invalidateQueries({ queryKey: ['routing-rules'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const save = async (body: any) => {
    try {
      if (modal?.mode === 'create') await routingApi.create(body);
      else await routingApi.update(body.id, body);
      toast('success', 'Routing rule saved');
      setModal(null);
      qc.invalidateQueries({ queryKey: ['routing-rules'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const del = async (id: number) => {
    try {
      await routingApi.delete(id);
      toast('success', 'Routing rule deleted');
      qc.invalidateQueries({ queryKey: ['routing-rules'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const handleDragStart = (id: number) => setDragging(id);
  const handleDragEnd = () => setDragging(null);
  const handleDragOver = (e: React.DragEvent, id: number) => {
    e.preventDefault();
    setDragOver(id);
  };
  const handleDragLeave = () => setDragOver(null);
  const handleDrop = async (e: React.DragEvent, targetId: number) => {
    e.preventDefault();
    if (!dragging || dragging === targetId) return setDragging(null);
    const fromIdx = items.findIndex(r => r.id === dragging);
    const toIdx = items.findIndex(r => r.id === targetId);
    if (fromIdx === -1 || toIdx === -1) return setDragging(null);
    const newItems = [...items];
    const [removed] = newItems.splice(fromIdx, 1);
    newItems.splice(toIdx, 0, removed);
    const newIds = newItems.map(r => r.id);
    try {
      await routingApi.reorder(newIds);
      toast('success', 'Order updated');
      qc.invalidateQueries({ queryKey: ['routing-rules'] });
    } catch (e: any) { toast('error', e.message); }
    setDragging(null);
    setDragOver(null);
  };

  const moveRule = async (id: number, direction: 'up' | 'down') => {
    const idx = items.findIndex(r => r.id === id);
    if (idx === -1) return;
    const newIdx = direction === 'up' ? idx - 1 : idx + 1;
    if (newIdx < 0 || newIdx >= items.length) return;
    const newItems = [...items];
    [newItems[idx], newItems[newIdx]] = [newItems[newIdx], newItems[idx]];
    const newIds = newItems.map(r => r.id);
    try {
      await routingApi.reorder(newIds);
      toast('success', 'Order updated');
      qc.invalidateQueries({ queryKey: ['routing-rules'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-aqua-text">Routing Rules</h1>
          <p className="text-sm text-aqua-muted">{items.length} rule{items.length !== 1 && 's'} configured</p>
        </div>
        <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Rule</button>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-64">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
          <input className="input pl-10" placeholder="Search tag, outbound, domain, IP…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </div>
        {selected.length > 0 && (
          <div className="flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated px-3 py-1.5 text-sm">
            <span className="text-aqua-muted">{selected.length} selected</span>
            <button className="btn-ghost text-xs" onClick={() => bulk('enable')}>Enable</button>
            <button className="btn-ghost text-xs" onClick={() => bulk('disable')}>Disable</button>
            <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm({ action: () => routingApi.bulk(selected, 'delete'), title: 'Delete rules', msg: `Delete ${selected.length} routing rule(s)?`, danger: true })}>Delete</button>
          </div>
        )}
      </div>

      {isLoading ? (
        <div className="flex justify-center py-12"><Spinner className="w-6 h-6 text-aqua-primary" /></div>
      ) : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Globe className="w-8 h-8" />} title="No routing rules yet"
          description="Create routing rules to control how traffic flows through outbounds. Rules are processed in order (priority)."
          action={<button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Rule</button>} /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="border-b border-aqua-border bg-aqua-bg/40">
                <tr>
                  <th className="table-th w-10"><input type="checkbox" className="accent-aqua-primary"
                    checked={selected.length === items.length && items.length > 0}
                    onChange={(e) => setSelected(e.target.checked ? items.map((i: any) => i.id) : [])} /></th>
                  <th className="table-th w-10"></th>
                  <th className="table-th w-10"></th>
                  <th className="table-th">Priority</th>
                  <th className="table-th">Type</th>
                  <th className="table-th">Inbound Tags</th>
                  <th className="table-th">Outbound Tag</th>
                  <th className="table-th">Domain / IP / Port</th>
                  <th className="table-th">Protocol / Network</th>
                  <th className="table-th">Status</th>
                  <th className="table-th text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {items.map((r: any, idx: number) => (
                  <tr key={r.id} className={`border-b border-aqua-border/40 hover:bg-aqua-elevated/30 ${dragging === r.id ? 'opacity-50' : ''} ${dragOver === r.id ? 'bg-aqua-primary/5' : ''}`}
                    draggable
                    onDragStart={() => handleDragStart(r.id)}
                    onDragEnd={handleDragEnd}
                    onDragOver={(e) => handleDragOver(e, r.id)}
                    onDragLeave={handleDragLeave}
                    onDrop={(e) => handleDrop(e, r.id)}>
                    <td className="table-td"><input type="checkbox" className="accent-aqua-primary" checked={selected.includes(r.id)} onChange={() => toggleSel(r.id)} /></td>
                    <td className="table-td">
                      <button className="rounded-lg p-1.5 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text" onClick={() => moveRule(r.id, 'up')} disabled={idx === 0}><ChevronUp className="w-4 h-4" /></button>
                    </td>
                    <td className="table-td">
                      <button className="rounded-lg p-1.5 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text" onClick={() => moveRule(r.id, 'down')} disabled={idx === items.length - 1}><ChevronDown className="w-4 h-4" /></button>
                    </td>
                    <td className="table-td font-mono text-aqua-muted text-sm">{r.priority}</td>
                    <td className="table-td"><Badge variant="aqua">{r.type}</Badge></td>
                    <td className="table-td text-sm text-aqua-muted font-mono">{r.inbound_tags || '—'}</td>
                    <td className="table-td"><Badge variant="green">{r.outbound_tag}</Badge></td>
                    <td className="table-td text-sm text-aqua-muted max-w-xs truncate">
                      {r.domain ? <span><Filter className="w-3 h-3 inline" /> {r.domain}</span> : ''}
                      {r.ip ? <span className="ml-2"><Globe className="w-3 h-3 inline" /> {r.ip}</span> : ''}
                      {r.port ? <span className="ml-2"><Network className="w-3 h-3 inline" /> {r.port}</span> : ''}
                      {!r.domain && !r.ip && !r.port && <span>—</span>}
                    </td>
                    <td className="table-td text-sm text-aqua-muted">
                      {r.protocol ? <span><Shield className="w-3 h-3 inline" /> {r.protocol}</span> : ''}
                      {r.network ? <span className="ml-2"><Link2 className="w-3 h-3 inline" /> {r.network}</span> : ''}
                      {!r.protocol && !r.network && <span>—</span>}
                    </td>
                    <td className="table-td">
                      {r.enable ? <Badge variant="green">enabled</Badge> : <Badge variant="muted">disabled</Badge>}
                    </td>
                    <td className="table-td">
                      <div className="flex justify-end gap-1">
                        <button title="Toggle" onClick={async () => { await routingApi.toggle(r.id); qc.invalidateQueries({ queryKey: ['routing-rules'] }); }} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text">
                          <Power className="w-4 h-4" />
                        </button>
                        <button title="Edit" onClick={() => setModal({ mode: 'edit', data: r })} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-aqua-text">
                          <Edit3 className="w-4 h-4" />
                        </button>
                        <button title="Delete" danger onClick={() => setConfirm({ action: () => del(r.id), title: 'Delete routing rule', msg: `Delete rule #${r.priority}?`, danger: true })} className="rounded-lg p-2 hover:bg-aqua-elevated text-aqua-muted hover:text-red-300">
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

      {modal && <RoutingModal mode={modal.mode} data={modal.data} inboundTags={inboundTags} outboundTags={allOutboundTags} types={types} onClose={() => setModal(null)} onSave={save} />}
      <ConfirmDialog
        open={!!confirm}
        title={confirm?.title || ''}
        message={confirm?.msg || ''}
        danger={confirm?.danger}
        confirmText="Delete"
        onConfirm={async () => { if (confirm) { await confirm.action(); setConfirm(null); qc.invalidateQueries({ queryKey: ['routing-rules'] }); } }}
        onCancel={() => setConfirm(null)} />
    </div>
  );
}

const RoutingModal: React.FC<{ mode: 'create' | 'edit'; data?: any; inboundTags: string[]; outboundTags: string[]; types: any[]; onClose: () => void; onSave: (b: any) => void }> = ({ mode, data, inboundTags, outboundTags, types, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data, priority: data?.priority ?? 0 } : { ...empty });

  const upd = (p: any) => setF({ ...f, ...p });

  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Routing Rule' : 'Edit Routing Rule'} size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button>
        <button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Type">
          <Select options={types.map(t => ({ value: t.value, label: t.label }))} value={f.type} onChange={(e) => upd({ type: e.target.value })} />
        </Field>
        <Field label="Priority"><input type="number" className="input" value={f.priority} onChange={(e) => upd({ priority: +e.target.value })} min="0" /></Field>
        <Field label="Outbound Tag">
          <Select options={outboundTags.map(t => ({ value: t, label: t }))} value={f.outbound_tag} onChange={(e) => upd({ outbound_tag: e.target.value })} />
        </Field>
        <Field label="Inbound Tags (comma-separated)">
          <input className="input" value={f.inbound_tags} onChange={(e) => upd({ inbound_tags: e.target.value })} placeholder="inbound-443, inbound-8080" />
        </Field>
        <Field label="Domain (comma-separated)"><input className="input" value={f.domain} onChange={(e) => upd({ domain: e.target.value })} placeholder="google.com, youtube.com" /></Field>
        <Field label="IP / CIDR (comma-separated)"><input className="input" value={f.ip} onChange={(e) => upd({ ip: e.target.value })} placeholder="1.1.1.1, 8.8.8.8/24, geoip:cn" /></Field>
        <Field label="Port"><input className="input" value={f.port} onChange={(e) => upd({ port: e.target.value })} placeholder="80, 443, 1000-2000" /></Field>
        <Field label="Protocol (comma-separated)"><input className="input" value={f.protocol} onChange={(e) => upd({ protocol: e.target.value })} placeholder="http, tls, quic" /></Field>
        <Field label="Network"><input className="input" value={f.network} onChange={(e) => upd({ network: e.target.value })} placeholder="tcp, udp" /></Field>
        <Field label="Source IP (comma-separated)"><input className="input" value={f.source_ip} onChange={(e) => upd({ source_ip: e.target.value })} placeholder="192.168.1.0/24" /></Field>
        <Field label="Source Port"><input className="input" value={f.source_port} onChange={(e) => upd({ source_port: e.target.value })} placeholder="1000-2000" /></Field>
        <Field label="Remark"><input className="input" value={f.remark} onChange={(e) => upd({ remark: e.target.value })} placeholder="Route Google to direct" /></Field>
      </div>

      <div className="mt-5 flex items-center gap-3">
        <Toggle checked={f.enable} onChange={(v) => upd({ enable: v })} />
        <span className="text-sm text-aqua-text">Enable this rule</span>
      </div>
    </Modal>
  );
};