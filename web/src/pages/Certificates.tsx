import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Shield, Plus, Trash2, Lock } from 'lucide-react';
import { certApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDate } from '../api/format';

export default function CertificatesPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [modal, setModal] = useState(false);
  const [confirm, setConfirm] = useState<null | number>(null);
  const [form, setForm] = useState({ domain: '', web_root: '/var/www/html', email: '' });
  const { data: list, isLoading } = useQuery({ queryKey: ['certs'], queryFn: () => certApi.list() });
  const items = list?.data || [];

  const issue = async () => {
    try { await certApi.issue(form); toast('success', 'Certificate request recorded. Run certbot via the CLI to issue.'); setModal(false); qc.invalidateQueries({ queryKey: ['certs'] }); }
    catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">SSL / Domains</h1><p className="text-sm text-aqua-muted">Let's Encrypt certificates and domain management</p></div>
        <button className="btn-primary" onClick={() => setModal(true)}><Plus className="w-4 h-4" /> Issue Certificate</button>
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Shield className="w-8 h-8" />} title="No certificates" description="Issue an SSL certificate for your panel or subscription domain." /></div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {items.map((c: any) => {
            const exp = c.not_after && new Date(c.not_after).getTime() < Date.now();
            return (
              <div key={c.id} className="card p-5">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-2"><Lock className="w-5 h-5 text-aqua-primary" /><div className="font-semibold text-aqua-text">{c.domain}</div></div>
                  <Badge variant={exp ? 'red' : 'green'}>{exp ? 'expired' : 'valid'}</Badge>
                </div>
                <div className="mt-3 space-y-1 text-xs text-aqua-muted">
                  <div>Issuer: <span className="text-aqua-text">{c.issuer}</span></div>
                  <div>Issued: {fmtDate(c.not_before)}</div>
                  <div>Expires: {fmtDate(c.not_after)}</div>
                  <div>Auto-renew: <span className="text-aqua-text">{c.auto_renew ? 'yes' : 'no'}</span></div>
                </div>
                <div className="mt-3 flex gap-1">
                  <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm(c.id)}><Trash2 className="w-3.5 h-3.5" /> Remove</button>
                </div>
              </div>
            );
          })}
        </div>
      )}
      <Modal open={modal} onClose={() => setModal(false)} title="Issue Certificate" size="md"
        footer={<><button className="btn-secondary" onClick={() => setModal(false)}>Cancel</button><button className="btn-primary" onClick={issue}>Request</button></>}>
        <div className="space-y-4">
          <Field label="Domain"><input className="input" value={form.domain} onChange={(e) => setForm({ ...form, domain: e.target.value })} placeholder="panel.example.com" /></Field>
          <Field label="Web root"><input className="input" value={form.web_root} onChange={(e) => setForm({ ...form, web_root: e.target.value })} /></Field>
          <Field label="Email"><input className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
          <div className="rounded-xl border border-aqua-border bg-aqua-bg/40 p-3 text-xs text-aqua-muted">
            The panel records the request and configures paths for certbot. Actual issuance runs via <code className="text-aqua-text">aquapanel-cli ssl issue &lt;domain&gt;</code> on the host.
          </div>
        </div>
      </Modal>
      <ConfirmDialog open={!!confirm} title="Remove certificate" message="Remove this certificate record? The certbot files on disk are not deleted." danger
        onConfirm={async () => { if (confirm) { try { await certApi.delete(confirm); toast('success', 'Removed'); qc.invalidateQueries({ queryKey: ['certs'] }); } catch (e:any) { toast('error', e.message); } setConfirm(null); } }} onCancel={() => setConfirm(null)} />
    </div>
  );
}
