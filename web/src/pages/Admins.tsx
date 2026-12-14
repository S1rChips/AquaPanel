import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { KeyRound, Plus, Trash2, ShieldCheck, Copy, Check } from 'lucide-react';
import { adminApi, accountApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDate, fmtRelative } from '../api/format';
import { useAuth } from '../hooks/useAuth';

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    try {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      const done = document.execCommand('copy');
      document.body.removeChild(ta);
      return done;
    } catch {
      return false;
    }
  }
}

export default function AdminsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const { user } = useAuth();
  const [modal, setModal] = useState(false);
  const [confirm, setConfirm] = useState<null | number>(null);
  const [form, setForm] = useState({ username: '', password: '', email: '', role: 'admin' });
  const { data: list, isLoading } = useQuery({ queryKey: ['admins'], queryFn: () => adminApi.list() });
  const { data: keys } = useQuery({ queryKey: ['api-keys'], queryFn: () => accountApi.apiKeys() });
  const { data: sessions } = useQuery({ queryKey: ['sessions'], queryFn: () => accountApi.sessions() });
  const items = list?.data || [];

  const create = async () => {
    try { await adminApi.create(form); toast('success', 'Administrator created'); setModal(false); setForm({ username: '', password: '', email: '', role: 'admin' }); qc.invalidateQueries({ queryKey: ['admins'] }); }
    catch (e: any) { toast('error', e.message); }
  };

  const [newKey, setNewKey] = useState('');
  const [createdKey, setCreatedKey] = useState<null | { id: number; name: string; key: string }>(null);
  const [copied, setCopied] = useState<number | null>(null);
  const doCopy = async (id: number, value: string) => {
    if (await copyText(value)) { setCopied(id); toast('success', 'API key copied to clipboard'); setTimeout(() => setCopied(null), 2000); }
    else toast('error', 'Copy failed — select the key manually');
  };
  const createKey = async () => {
    try {
      const r = await accountApi.createApiKey(newKey || 'api-key');
      toast('success', 'API key created');
      setNewKey('');
      qc.invalidateQueries({ queryKey: ['api-keys'] });
      if (r?.data?.key) setCreatedKey({ id: r.data.id, name: r.data.name || 'api-key', key: r.data.key });
    }
    catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Administrators</h1><p className="text-sm text-aqua-muted">Role-based access control and security</p></div>
        <button className="btn-primary" onClick={() => setModal(true)}><Plus className="w-4 h-4" /> New Admin</button>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <div className="card overflow-hidden">
          <div className="border-b border-aqua-border px-5 py-3"><h2 className="text-sm font-semibold text-aqua-text">Administrators</h2></div>
          {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? <EmptyState icon={<KeyRound className="w-8 h-8" />} title="No admins" /> : (
            <div className="overflow-x-auto"><table className="w-full">
              <thead className="border-b border-aqua-border bg-aqua-bg/40"><tr><th className="table-th">Username</th><th className="table-th">Email</th><th className="table-th">Role</th><th className="table-th">2FA</th><th className="table-th">Last login</th><th className="table-th"></th></tr></thead>
              <tbody>
                {items.map((a: any) => (
                  <tr key={a.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                    <td className="table-td font-medium">{a.username}{user?.id === a.id && <span className="ml-2 text-xs text-aqua-muted">(you)</span>}</td>
                    <td className="table-td text-aqua-muted">{a.email || '—'}</td>
                    <td className="table-td"><Badge variant={a.role === 'superadmin' ? 'aqua' : 'muted'}>{a.role}</Badge></td>
                    <td className="table-td">{a.totp_enabled ? <Badge variant="green">on</Badge> : <Badge variant="muted">off</Badge>}</td>
                    <td className="table-td text-xs text-aqua-muted">{a.last_login ? fmtRelative(a.last_login) : 'never'}</td>
                    <td className="table-td text-right">{a.role !== 'superadmin' && <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm(a.id)}><Trash2 className="w-3.5 h-3.5" /></button>}</td>
                  </tr>
                ))}
              </tbody>
            </table></div>
          )}
        </div>

        <div className="card overflow-hidden">
          <div className="border-b border-aqua-border px-5 py-3 flex items-center justify-between"><h2 className="text-sm font-semibold text-aqua-text">API Keys</h2><span className="text-xs text-aqua-muted">Use as <code className="text-aqua-primary">X-API-Key</code> header</span></div>
          <div className="p-4 border-b border-aqua-border flex gap-2">
            <input className="input" placeholder="Key name" value={newKey} onChange={(e) => setNewKey(e.target.value)} />
            <button className="btn-primary" onClick={createKey}><Plus className="w-4 h-4" /></button>
          </div>
          <div className="overflow-x-auto"><table className="w-full">
            <tbody>
              {(keys?.data || []).map((k: any) => (
                <tr key={k.id} className="border-b border-aqua-border/40">
                  <td className="table-td font-medium">{k.name}</td>
                  <td className="table-td text-xs text-aqua-muted font-mono" title={k.key}>{k.key?.slice(0, 16) || '••••'}…</td>
                  <td className="table-td text-xs text-aqua-muted">{k.last_used ? fmtRelative(k.last_used) : 'never'}</td>
                  <td className="table-td text-right whitespace-nowrap">
                    {k.key && <button className="btn-ghost text-xs text-aqua-primary mr-1" title="Copy API key" onClick={() => doCopy(k.id, k.key)}>
                      {copied === k.id ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
                    </button>}
                    <button className="btn-ghost text-xs text-red-300" onClick={async () => { await accountApi.deleteApiKey(k.id); qc.invalidateQueries({ queryKey: ['api-keys'] }); }}><Trash2 className="w-3.5 h-3.5" /></button>
                  </td>
                </tr>
              ))}
              {(keys?.data || []).length === 0 && <tr><td className="table-td text-center text-aqua-muted py-6">No API keys</td></tr>}
            </tbody>
          </table></div>
        </div>
      </div>

      <div className="card p-4 flex items-start gap-3">
        <ShieldCheck className="w-5 h-5 text-aqua-primary mt-0.5" />
        <div className="text-sm text-aqua-muted">
          <div className="text-aqua-text font-medium">Security notes</div>
          <div className="mt-1">Passwords are hashed with bcrypt. JWT tokens expire after 24h. Two-factor authentication via TOTP is supported per administrator.</div>
        </div>
      </div>

      <Modal open={modal} onClose={() => setModal(false)} title="New Administrator" size="md"
        footer={<><button className="btn-secondary" onClick={() => setModal(false)}>Cancel</button><button className="btn-primary" onClick={create}>Create</button></>}>
        <div className="grid grid-cols-2 gap-4">
          <Field label="Username"><input className="input" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} /></Field>
          <Field label="Email"><input className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
          <Field label="Password"><input type="password" className="input" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} /></Field>
          <Field label="Role"><select className="input" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}><option value="admin">admin</option><option value="superadmin">superadmin</option></select></Field>
        </div>
      </Modal>

      {/* New API key — shown once, with copy button */}
      <Modal open={!!createdKey} onClose={() => setCreatedKey(null)} title="API Key Created" size="md"
        footer={<>
          <button className="btn-secondary" onClick={() => setCreatedKey(null)}>Close</button>
          <button className="btn-primary" onClick={() => createdKey && doCopy(-1, createdKey.key)}><Copy className="w-4 h-4" /> Copy Key</button>
        </>}>
        <div className="space-y-3">
          <div className="text-sm text-aqua-muted">Copy this key now — it stays fully visible in the panel (Settings → API Keys) until deleted, but keep it secret.</div>
          <div className="rounded-xl border border-aqua-primary/30 bg-aqua-bg/60 p-3 font-mono text-xs text-aqua-text break-all select-all">{createdKey?.key}</div>
          <div className="text-xs text-aqua-muted">Example: <code className="text-aqua-primary">curl -H "X-API-Key: &lt;key&gt;" http://host:5432/api/dashboard</code></div>
        </div>
      </Modal>
      <ConfirmDialog open={!!confirm} title="Delete administrator" message="Remove this administrator account?" danger
        onConfirm={async () => { if (confirm) { try { await adminApi.delete(confirm); toast('success', 'Deleted'); qc.invalidateQueries({ queryKey: ['admins'] }); } catch (e:any) { toast('error', e.message); } setConfirm(null); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}
