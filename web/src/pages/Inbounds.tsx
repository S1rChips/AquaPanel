import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Plus, Search, Server, QrCode, Edit3, Trash2, Power, Download, Upload, Copy,
  Globe, Shield, Network as NetIcon, MoreVertical, ExternalLink, Lock, Unlock,
  Cpu, Monitor, Smartphone, Wifi, Globe as GlobeIcon, Lock as LockIcon
} from 'lucide-react';
import { inboundApi, clientApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner, Toggle, Select, Tabs, TabList, Tab, TabPanel } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtBytes, fmtDate } from '../api/format';

const empty = {
  remark: '', protocol: 'vless', port: 443, listen_ip: '0.0.0.0', listen_domain: '',
  network: 'tcp', security: 'none', tag: '', enable: true, total: 0,
  flow: '', fp: 'chrome', spider_x: '', public_key: '', short_ids: '',
  fallback: '{}', mux: '{}', proxy_protocol: false, alpn: 'h2,http/1.1',
  tls: { server_name: '', min_version: '1.2', max_version: '1.3', alpn: 'h2,http/1.1', cert_file: '', key_file: '' },
  reality: { show: false, dest: '1.1.1.1:443', xver: 0, server_names: 'www.cloudflare.com', private_key: '', public_key: '', short_ids: '' },
  transport: { network: 'ws', path: '/', host: '', service_name: '', mode: '' },
  sniffing: { enabled: true, dest_override: 'http,tls,quic', metadata_only: false, route_only: false },
  allocate: { strategy: 'random', refresh: 5 },
  settings: '{}',
};

export default function InboundsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [search, setSearch] = useState('');
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [qr, setQr] = useState<null | { id: number; remark: string }>(null);
  const [importOpen, setImportOpen] = useState(false);
  const [importUri, setImportUri] = useState('');
  const [selected, setSelected] = useState<number[]>([]);
  const [confirm, setConfirm] = useState<null | { action: () => Promise<any>; title: string; msg: string; danger?: boolean }>(null);

  const { data: list, isLoading } = useQuery({
    queryKey: ['inbounds', search],
    queryFn: () => inboundApi.list(search),
  });
  const { data: opts } = useQuery({ queryKey: ['inbound-options'], queryFn: () => inboundApi.options() });

  const items = list?.data || [];
  const protocols = opts?.data?.protocols || {};

  const toggleSel = (id: number) => setSelected((s) => s.includes(id) ? s.filter((x) => x !== id) : [...s, id]);
  const bulk = async (op: string) => {
    if (selected.length === 0) return;
    try {
      await inboundApi.bulk(selected, op);
      toast('success', `Bulk ${op} done`);
      setSelected([]);
      qc.invalidateQueries({ queryKey: ['inbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const save = async (body: any) => {
    try {
      if (modal?.mode === 'create') await inboundApi.create(body);
      else await inboundApi.update(body.id, body);
      toast('success', 'Inbound saved');
      setModal(null);
      qc.invalidateQueries({ queryKey: ['inbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const del = async (id: number) => {
    try {
      await inboundApi.delete(id);
      toast('success', 'Inbound deleted');
      qc.invalidateQueries({ queryKey: ['inbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  const doImport = async () => {
    try {
      await inboundApi.import(importUri);
      toast('success', 'Inbound imported');
      setImportOpen(false); setImportUri('');
      qc.invalidateQueries({ queryKey: ['inbounds'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-aqua-text">Inbounds</h1>
          <p className="text-sm text-aqua-muted">{items.length} inbound{items.length !== 1 && 's'} configured</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-secondary" onClick={() => setImportOpen(true)}><Upload className="w-4 h-4" /> Import</button>
          <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Inbound</button>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <div className="relative flex-1 min-w-64">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
          <input className="input pl-10" placeholder="Search remark or protocol…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </div>
        {selected.length > 0 && (
          <div className="flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated px-3 py-1.5 text-sm">
            <span className="text-aqua-muted">{selected.length} selected</span>
            <button className="btn-ghost text-xs" onClick={() => bulk('enable')}>Enable</button>
            <button className="btn-ghost text-xs" onClick={() => bulk('disable')}>Disable</button>
            <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm({ action: () => inboundApi.bulk(selected, 'delete'), title: 'Delete inbounds', msg: `Delete ${selected.length} inbound(s)? This also removes their clients.`, danger: true })}>Delete</button>
          </div>
        )}
      </div>

      {isLoading ? (
        <div className="flex justify-center py-12"><Spinner className="w-6 h-6 text-aqua-primary" /></div>
      ) : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Server className="w-8 h-8" />} title="No inbounds yet"
          description="Create your first inbound to start serving VPN clients."
          action={<button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Inbound</button>} /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="border-b border-aqua-border bg-aqua-bg/40">
                <tr>
                  <th className="table-th w-10"><input type="checkbox" className="accent-aqua-primary"
                    checked={selected.length === items.length && items.length > 0}
                    onChange={(e) => setSelected(e.target.checked ? items.map((i: any) => i.id) : [])} /></th>
                  <th className="table-th">Remark</th>
                  <th className="table-th">Protocol</th>
                  <th className="table-th">Port</th>
                  <th className="table-th">Network</th>
                  <th className="table-th">Security</th>
                  <th className="table-th">Clients</th>
                  <th className="table-th">Traffic</th>
                  <th className="table-th">Status</th>
                  <th className="table-th text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {items.map((inb: any) => (
                  <tr key={inb.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                    <td className="table-td"><input type="checkbox" className="accent-aqua-primary" checked={selected.includes(inb.id)} onChange={() => toggleSel(inb.id)} /></td>
                    <td className="table-td">
                      <div className="font-medium text-aqua-text">{inb.remark || '—'}</div>
                      <div className="text-xs text-aqua-muted font-mono">{inb.tag}</div>
                    </td>
                    <td className="table-td"><Badge variant="aqua">{inb.protocol}</Badge></td>
                    <td className="table-td font-mono">{inb.port}</td>
                    <td className="table-td"><span className="flex items-center gap-1.5 text-aqua-muted"><NetIcon className="w-3.5 h-3.5" />{inb.network || 'tcp'}</span></td>
                    <td className="table-td">
                      {inb.security === 'tls' && <Badge variant="green"><Shield className="w-3 h-3" /> TLS</Badge>}
                      {inb.security === 'reality' && <Badge variant="aqua"><Shield className="w-3 h-3" /> REALITY</Badge>}
                      {(!inb.security || inb.security === 'none') && <Badge variant="muted">none</Badge>}
                    </td>
                    <td className="table-td">{inb.client_count}</td>
                    <td className="table-td text-xs text-aqua-muted">{fmtBytes(inb.up + inb.down)}</td>
                    <td className="table-td">
                      {inb.enable ? <Badge variant="green">enabled</Badge> : <Badge variant="muted">disabled</Badge>}
                    </td>
                    <td className="table-td">
                      <div className="flex justify-end gap-1">
                        <IconBtn title="Toggle" onClick={async () => { await inboundApi.toggle(inb.id); qc.invalidateQueries({ queryKey: ['inbounds'] }); }}><Power className="w-4 h-4" /></IconBtn>
                        <IconBtn title="QR" onClick={() => setQr({ id: inb.id, remark: inb.remark })}><QrCode className="w-4 h-4" /></IconBtn>
                        <IconBtn title="Edit" onClick={() => setModal({ mode: 'edit', data: inb })}><Edit3 className="w-4 h-4" /></IconBtn>
                        <IconBtn title="Delete" danger onClick={() => setConfirm({ action: () => del(inb.id), title: 'Delete inbound', msg: `Delete "${inb.remark}"? All its clients will be removed.`, danger: true })}><Trash2 className="w-4 h-4" /></IconBtn>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {modal && <InboundModal mode={modal.mode} data={modal.data} protocols={protocols} onClose={() => setModal(null)} onSave={save} />}
      {qr && <QRModal id={qr.id} remark={qr.remark} onClose={() => setQr(null)} />}
      <Modal open={importOpen} onClose={() => setImportOpen(false)} title="Import Inbound" size="md"
        footer={<><button className="btn-secondary" onClick={() => setImportOpen(false)}>Cancel</button><button className="btn-primary" onClick={doImport}>Import</button></>}>
        <Field label="Share URI" hint="Supports vless://, vmess://, trojan://, ss://">
          <textarea className="input min-h-32 font-mono text-xs" placeholder="vless://uuid@host:443?…" value={importUri} onChange={(e) => setImportUri(e.target.value)} />
        </Field>
      </Modal>
      <ConfirmDialog
        open={!!confirm}
        title={confirm?.title || ''}
        message={confirm?.msg || ''}
        danger={confirm?.danger}
        confirmText="Delete"
        onConfirm={async () => { if (confirm) { await confirm.action(); setConfirm(null); qc.invalidateQueries({ queryKey: ['inbounds'] }); } }}
        onCancel={() => setConfirm(null)} />
    </div>
  );
}

const IconBtn: React.FC<{ title: string; onClick: () => void; children: React.ReactNode; danger?: boolean }> = ({ title, onClick, children, danger }) => (
  <button title={title} onClick={onClick} className={`rounded-lg p-2 hover:bg-aqua-elevated ${danger ? 'text-aqua-muted hover:text-red-300' : 'text-aqua-muted hover:text-aqua-text'}`}>{children}</button>
);

const QRModal: React.FC<{ id: number; remark: string; onClose: () => void }> = ({ id, remark, onClose }) => {
  const [src, setSrc] = useState('');
  const [link, setLink] = useState('');
  React.useEffect(() => {
    inboundApi.raw(`/inbounds/${id}/qr`).then((r) => r.blob()).then((b) => setSrc(URL.createObjectURL(b)));
    clientApi.listByInbound(id).then((r) => {
      const first = (r.data || [])[0];
      if (first) clientApi.link(first.id).then((l) => setLink(l.data.link));
    });
  }, [id]);
  return (
    <Modal open onClose={onClose} title={`QR · ${remark}`} size="sm">
      <div className="flex flex-col items-center gap-3">
        {src ? <img src={src} alt="qr" className="rounded-xl bg-white p-3" /> : <Spinner className="w-6 h-6 text-aqua-primary" />}
        {link && (
          <div className="w-full">
            <div className="text-xs text-aqua-muted mb-1">Share link</div>
            <div className="flex items-center gap-2">
              <input className="input text-xs font-mono" readOnly value={link} />
              <button className="btn-secondary" onClick={() => { navigator.clipboard.writeText(link); }}><Copy className="w-3.5 h-3.5" /></button>
            </div>
          </div>
        )}
      </div>
    </Modal>
  );
};

const InboundModal: React.FC<{ mode: 'create' | 'edit'; data?: any; protocols: any; onClose: () => void; onSave: (b: any) => void }> = ({ mode, data, protocols, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...empty, ...data,
    tls: data?.tls || empty.tls, reality: data?.reality || empty.reality,
    transport: data?.transport || empty.transport, sniffing: data?.sniffing || empty.sniffing,
    allocate: data?.allocate || empty.allocate,
  } : { ...empty });
  const [activeTab, setActiveTab] = useState('basic');
  const allowedTransports = protocols[f.protocol] || ['tcp'];
  const allowedSecs = f.protocol === 'vless' ? ['none', 'tls', 'reality'] : f.protocol === 'trojan' ? ['tls'] : ['none', 'tls'];

  const upd = (p: any) => setF({ ...f, ...p });
  const updT = (k: string, v: any) => setF({ ...f, [k]: { ...f[k], ...v } });

  const tabs = [
    { id: 'basic', label: 'Basic', icon: <Server className="w-4 h-4" /> },
    { id: 'network', label: 'Network', icon: <Globe className="w-4 h-4" /> },
    { id: 'security', label: 'Security', icon: <Shield className="w-4 h-4" /> },
    { id: 'tls', label: 'TLS', icon: <Lock className="w-4 h-4" />, show: f.security === 'tls' },
    { id: 'reality', label: 'REALITY', icon: <Cpu className="w-4 h-4" />, show: f.security === 'reality' },
    { id: 'transport', label: 'Transport', icon: <Wifi className="w-4 h-4" />, show: f.network !== 'tcp' },
    { id: 'fallback', label: 'Fallback', icon: <ExternalLink className="w-4 h-4" />, show: f.security === 'tls' || f.security === 'reality' },
    { id: 'mux', label: 'Mux', icon: <Monitor className="w-4 h-4" /> },
    { id: 'fingerprint', label: 'Fingerprint', icon: <Smartphone className="w-4 h-4" /> },
    { id: 'advanced', label: 'Advanced', icon: <GlobeIcon className="w-4 h-4" /> },
  ].filter((tab) => tab.show !== false);

  React.useEffect(() => {
    if (!tabs.some((tab) => tab.id === activeTab)) setActiveTab('basic');
  }, [activeTab, f.security, f.network]);

  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Inbound' : 'Edit Inbound'} size="xl"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button>
        <button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      
      <Tabs value={activeTab} onChange={setActiveTab}>
        <TabList className="inbound-tab-list mb-1 w-full min-w-0 max-w-full flex-nowrap gap-2 overflow-x-auto overscroll-x-contain pb-2">
          {tabs.map((tab) => (
            <Tab key={tab.id} value={tab.id} className="inbound-tab-button flex shrink-0 items-center justify-center gap-2 whitespace-nowrap px-3 py-2.5 text-xs sm:px-4">
              {tab.icon}
              <span>{tab.label}</span>
            </Tab>
          ))}
        </TabList>

        <TabPanel value="basic" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Remark"><input className="input" value={f.remark} onChange={(e) => upd({ remark: e.target.value })} placeholder="My VLESS Server" /></Field>
            <Field label="Tag"><input className="input" value={f.tag} onChange={(e) => upd({ tag: e.target.value })} placeholder="auto" /></Field>
            <Field label="Protocol">
              <select className="input" value={f.protocol} onChange={(e) => upd({ protocol: e.target.value, network: (protocols[e.target.value] || ['tcp']).includes('tcp') ? 'tcp' : (protocols[e.target.value] || ['tcp'])[0], security: e.target.value === 'trojan' ? 'tls' : 'none' })}>
                {Object.keys(protocols).map((p) => <option key={p} value={p}>{p}</option>)}
              </select>
            </Field>
            <Field label="Port"><input type="number" className="input" value={f.port} onChange={(e) => upd({ port: +e.target.value })} /></Field>
            <Field label="Listen IP"><input className="input" value={f.listen_ip} onChange={(e) => upd({ listen_ip: e.target.value })} placeholder="0.0.0.0" /></Field>
            <Field label="Listen Domain"><input className="input" value={f.listen_domain} onChange={(e) => upd({ listen_domain: e.target.value })} placeholder="example.com (optional)" /></Field>
            <Field label="Total limit (GB, 0=∞)"><input type="number" className="input" value={f.total} onChange={(e) => upd({ total: +e.target.value })} /></Field>
          </div>
          
          <div className="flex items-center gap-3">
            <Toggle checked={f.enable} onChange={(v) => upd({ enable: v })} />
            <span className="text-sm text-aqua-text">Enable this inbound</span>
          </div>
        </TabPanel>

        <TabPanel value="network" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Network">
              <select className="input" value={f.network} onChange={(e) => upd({ network: e.target.value, transport: { ...f.transport, network: e.target.value } })}>
                {allowedTransports.map((t: string) => <option key={t} value={t}>{t.toUpperCase()}</option>)}
              </select>
            </Field>
            <Field label="Security">
              <select className="input" value={f.security} onChange={(e) => upd({ security: e.target.value })}>
                {allowedSecs.map((s: string) => <option key={s} value={s}>{s.toUpperCase()}</option>)}
              </select>
            </Field>
          </div>
        </TabPanel>

        <TabPanel value="security" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Flow (VLESS only)">
              <select className="input" value={f.flow} onChange={(e) => upd({ flow: e.target.value })}>
                <option value="">None</option>
                <option value="xtls-rprx-vision">xtls-rprx-vision</option>
                <option value="xtls-rprx-direct">xtls-rprx-direct</option>
              </select>
            </Field>
            <Field label="Fingerprint">
              <select className="input" value={f.fp} onChange={(e) => upd({ fp: e.target.value })}>
                <option value="chrome">Chrome</option>
                <option value="firefox">Firefox</option>
                <option value="safari">Safari</option>
                <option value="edge">Edge</option>
                <option value="360">360 Browser</option>
                <option value="qq">QQ Browser</option>
                <option value="ios">iOS</option>
                <option value="android">Android</option>
                <option value="random">Random</option>
                <option value="randomized">Randomized</option>
              </select>
            </Field>
          </div>
          
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="SpiderX (REALITY)"><input className="input font-mono text-xs" value={f.spider_x} onChange={(e) => upd({ spider_x: e.target.value })} placeholder="/=" /></Field>
            <Field label="Public Key (REALITY)"><input className="input font-mono text-xs" value={f.public_key} onChange={(e) => upd({ public_key: e.target.value })} placeholder="Auto-generated" /></Field>
            <Field label="Short IDs (REALITY, comma)"><input className="input" value={f.short_ids} onChange={(e) => upd({ short_ids: e.target.value })} placeholder="auto" /></Field>
          </div>
          
          <div className="flex items-center gap-3">
            <Toggle checked={f.proxy_protocol} onChange={(v) => upd({ proxy_protocol: v })} />
            <span className="text-sm text-aqua-text">Enable PROXY Protocol</span>
          </div>
        </TabPanel>

        <TabPanel value="tls" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Server Name (SNI)"><input className="input" value={f.tls.server_name} onChange={(e) => updT('tls', { server_name: e.target.value })} placeholder="example.com" /></Field>
            <Field label="ALPN"><input className="input" value={f.tls.alpn} onChange={(e) => updT('tls', { alpn: e.target.value })} placeholder="h2,http/1.1" /></Field>
            <Field label="Min Version"><input className="input" value={f.tls.min_version} onChange={(e) => updT('tls', { min_version: e.target.value })} placeholder="1.2" /></Field>
            <Field label="Max Version"><input className="input" value={f.tls.max_version} onChange={(e) => updT('tls', { max_version: e.target.value })} placeholder="1.3" /></Field>
            <Field label="Cert File"><input className="input" value={f.tls.cert_file} onChange={(e) => updT('tls', { cert_file: e.target.value })} placeholder="/path/to/cert.pem" /></Field>
            <Field label="Key File"><input className="input" value={f.tls.key_file} onChange={(e) => updT('tls', { key_file: e.target.value })} placeholder="/path/to/key.pem" /></Field>
          </div>
        </TabPanel>

        <TabPanel value="reality" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Dest"><input className="input" value={f.reality.dest} onChange={(e) => updT('reality', { dest: e.target.value })} placeholder="1.1.1.1:443" /></Field>
            <Field label="Server Names (comma)"><input className="input" value={f.reality.server_names} onChange={(e) => updT('reality', { server_names: e.target.value })} placeholder="www.cloudflare.com" /></Field>
            <Field label="Private Key"><input className="input font-mono text-xs" value={f.reality.private_key} onChange={(e) => updT('reality', { private_key: e.target.value })} placeholder="Auto-generate" /></Field>
            <Field label="Short IDs (comma)"><input className="input" value={f.reality.short_ids} onChange={(e) => updT('reality', { short_ids: e.target.value })} placeholder="auto" /></Field>
            <Field label="Xver"><input type="number" className="input" value={f.reality.xver} onChange={(e) => updT('reality', { xver: +e.target.value })} min="0" max="1" /></Field>
            <Field label="Show"><input className="input" type="checkbox" checked={f.reality.show} onChange={(e) => updT('reality', { show: e.target.checked })} /></Field>
          </div>
        </TabPanel>

        <TabPanel value="transport" className="space-y-4">
          {f.network === 'ws' && (
            <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
              <Field label="Path"><input className="input" value={f.transport.path} onChange={(e) => updT('transport', { path: e.target.value })} placeholder="/" /></Field>
              <Field label="Host"><input className="input" value={f.transport.host} onChange={(e) => updT('transport', { host: e.target.value })} placeholder="example.com" /></Field>
            </div>
          )}
          {f.network === 'grpc' && (
            <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
              <Field label="Service Name"><input className="input" value={f.transport.service_name} onChange={(e) => updT('transport', { service_name: e.target.value })} placeholder="grpc" /></Field>
              <Field label="Mode">
                <select className="input" value={f.transport.mode} onChange={(e) => updT('transport', { mode: e.target.value })}>
                  <option value="">gun</option>
                  <option value="multi">multi</option>
                </select>
              </Field>
            </div>
          )}
          {f.network === 'httpupgrade' && (
            <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
              <Field label="Path"><input className="input" value={f.transport.path} onChange={(e) => updT('transport', { path: e.target.value })} placeholder="/" /></Field>
              <Field label="Host"><input className="input" value={f.transport.host} onChange={(e) => updT('transport', { host: e.target.value })} placeholder="example.com" /></Field>
            </div>
          )}
          {f.network === 'splithttp' && (
            <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
              <Field label="Path"><input className="input" value={f.transport.path} onChange={(e) => updT('transport', { path: e.target.value })} placeholder="/" /></Field>
              <Field label="Mode"><input className="input" value={f.transport.mode} onChange={(e) => updT('transport', { mode: e.target.value })} placeholder="auto" /></Field>
            </div>
          )}
        </TabPanel>

        <TabPanel value="fallback" className="space-y-4">
          <Field label="Fallback Config (JSON)">
            <textarea className="input min-h-40 font-mono text-xs" value={f.fallback} onChange={(e) => upd({ fallback: e.target.value })} placeholder='{"dest": "80", "xver": 1}' />
          </Field>
          <p className="text-xs text-aqua-muted">{`Configure fallback for TLS/REALITY on port 443. Example: {"dest": "80", "xver": 1, "alpn": "h2,http/1.1"}`}</p>
        </TabPanel>

        <TabPanel value="mux" className="space-y-4">
          <Field label="Multiplex Config (JSON)">
            <textarea className="input min-h-40 font-mono text-xs" value={f.mux} onChange={(e) => upd({ mux: e.target.value })} placeholder='{"enabled": true, "concurrency": 8, "xudp_concurrency": 8}' />
          </Field>
          <p className="text-xs text-aqua-muted">Configure Mux settings for better performance.</p>
        </TabPanel>

        <TabPanel value="fingerprint" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Fingerprint">
              <select className="input" value={f.fp} onChange={(e) => upd({ fp: e.target.value })}>
                <option value="chrome">Chrome</option>
                <option value="firefox">Firefox</option>
                <option value="safari">Safari</option>
                <option value="edge">Edge</option>
                <option value="360">360 Browser</option>
                <option value="qq">QQ Browser</option>
                <option value="ios">iOS</option>
                <option value="android">Android</option>
                <option value="random">Random</option>
                <option value="randomized">Randomized</option>
              </select>
            </Field>
          </div>
          <p className="text-xs text-aqua-muted">TLS fingerprint for bypassing DPI. Randomized changes on each connection.</p>
        </TabPanel>

        <TabPanel value="advanced" className="space-y-4">
          <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">
            <Field label="Sniffing Enabled">
              <Toggle checked={f.sniffing.enabled} onChange={(v) => updT('sniffing', { enabled: v })} />
            </Field>
            <Field label="Dest Override"><input className="input" value={f.sniffing.dest_override} onChange={(e) => updT('sniffing', { dest_override: e.target.value })} placeholder="http,tls,quic" /></Field>
            <Field label="Allocate Strategy">
              <select className="input" value={f.allocate.strategy} onChange={(e) => updT('allocate', { strategy: e.target.value })}>
                <option value="always">Always</option>
                <option value="random">Random</option>
              </select>
            </Field>
            <Field label="Allocate Refresh (min)"><input type="number" className="input" value={f.allocate.refresh} onChange={(e) => updT('allocate', { refresh: +e.target.value })} /></Field>
          </div>
          
          <Field label="Settings (JSON - Protocol Specific)">
            <textarea className="input min-h-40 font-mono text-xs" value={f.settings} onChange={(e) => upd({ settings: e.target.value })} placeholder='{"clients": []}' />
          </Field>
          <p className="text-xs text-aqua-muted">Advanced protocol-specific settings in JSON format.</p>
        </TabPanel>

      </Tabs>
    </Modal>
  );
};

const Section: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mt-5 rounded-xl border border-aqua-border bg-aqua-bg/30 p-4">
    <div className="mb-3 text-xs font-semibold uppercase tracking-wider text-aqua-muted">{title}</div>
    <div className="grid min-w-0 grid-cols-1 gap-4 sm:grid-cols-2">{children}</div>
  </div>
);
