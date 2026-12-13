import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { KeyRound, Plus, Trash2, ShieldCheck } from 'lucide-react';
import { adminApi, accountApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDate, fmtRelative } from '../api/format';
import { useAuth } from '../hooks/useAuth';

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
  const createKey = async () => {
    try { const r = await accountApi.createApiKey(newKey || 'api-key'); toast('success', 'API key created'); setNewKey(''); qc.invalidateQueries({ queryKey: ['api-keys'] }); if (r?.data?.key) toast('info', `Key: ${r.data.key.slice(0,16)}…`); }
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
          <div className="border-b border-aqua-border px-5 py-3"><h2 className="text-sm font-semibold text-aqua-text">API Keys</h2></div>
          <div className="p-4 border-b border-aqua-border flex gap-2">
            <input className="input" placeholder="Key name" value={newKey} onChange={(e) => setNewKey(e.target.value)} />
            <button className="btn-primary" onClick={createKey}><Plus className="w-4 h-4" /></button>
          </div>
          <div className="overflow-x-auto"><table className="w-full">
            <tbody>
              {(keys?.data || []).map((k: any) => (
                <tr key={k.id} className="border-b border-aqua-border/40">
                  <td className="table-td font-medium">{k.name}</td>
                  <td className="table-td text-xs text-aqua-muted font-mono">{k.key?.slice(0, 16) || '••••'}…</td>
                  <td className="table-td text-xs text-aqua-muted">{k.last_used ? fmtRelative(k.last_used) : 'never'}</td>
                  <td className="table-td text-right"><button className="btn-ghost text-xs text-red-300" onClick={async () => { await accountApi.deleteApiKey(k.id); qc.invalidateQueries({ queryKey: ['api-keys'] }); }}><Trash2 className="w-3.5 h-3.5" /></button></td>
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
      <ConfirmDialog open={!!confirm} title="Delete administrator" message="Remove this administrator account?" danger
        onConfirm={async () => { if (confirm) { try { await adminApi.delete(confirm); toast('success', 'Deleted'); qc.invalidateQueries({ queryKey: ['admins'] }); } catch (e:any) { toast('error', e.message); } setConfirm(null); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}
