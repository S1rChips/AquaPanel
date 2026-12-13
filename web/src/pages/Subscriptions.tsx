import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Link2, Plus, Edit3, Trash2, Copy, Eye, Star } from 'lucide-react';
import { subApi } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Field, Modal, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';

export default function SubscriptionsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const [modal, setModal] = useState<null | { mode: 'create' | 'edit'; data?: any }>(null);
  const [preview, setPreview] = useState<any>(null);
  const [confirm, setConfirm] = useState<null | number>(null);

  const { data: list, isLoading } = useQuery({ queryKey: ['sub-templates'], queryFn: () => subApi.listTemplates() });
  const items = list?.data || [];

  const save = async (b: any) => {
    try {
      if (modal?.mode === 'create') await subApi.createTemplate(b);
      else await subApi.updateTemplate(b.id, b);
      toast('success', 'Template saved'); setModal(null); qc.invalidateQueries({ queryKey: ['sub-templates'] });
    } catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-aqua-text">Subscriptions</h1>
          <p className="text-sm text-aqua-muted">Customizable subscription templates and live preview</p>
        </div>
        <button className="btn-primary" onClick={() => setModal({ mode: 'create' })}><Plus className="w-4 h-4" /> New Template</button>
      </div>

      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<Link2 className="w-8 h-8" />} title="No templates" description="Create a subscription template to customize client output." /></div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {items.map((t: any) => (
            <div key={t.id} className="card p-5 flex flex-col gap-3">
              <div className="flex items-start justify-between">
                <div>
                  <div className="font-semibold text-aqua-text">{t.name}</div>
                  <div className="text-xs text-aqua-muted">{t.brand_name}</div>
                </div>
                <div className="flex gap-1">
                  {t.is_default && <Badge variant="aqua"><Star className="w-3 h-3" /> default</Badge>}
                  {t.is_builtin && <Badge variant="muted">builtin</Badge>}
                </div>
              </div>
              <div className="flex flex-wrap gap-1.5">
                <Badge variant="aqua">{t.format}</Badge>
                <Badge variant="muted">{t.update_interval}h update</Badge>
              </div>
              <p className="text-xs text-aqua-muted line-clamp-2">{t.description || '—'}</p>
              <div className="mt-auto flex gap-1">
                <button className="btn-secondary text-xs flex-1" onClick={() => setPreview(t)}><Eye className="w-3.5 h-3.5" /> Preview</button>
                {!t.is_builtin && <button className="btn-ghost text-xs" onClick={() => setModal({ mode: 'edit', data: t })}><Edit3 className="w-3.5 h-3.5" /></button>}
                {!t.is_builtin && <button className="btn-ghost text-xs text-red-300" onClick={() => setConfirm(t.id)}><Trash2 className="w-3.5 h-3.5" /></button>}
              </div>
            </div>
          ))}
        </div>
      )}

      {modal && <TemplateModal mode={modal.mode} data={modal.data} onClose={() => setModal(null)} onSave={save} />}
      {preview && <PreviewModal tpl={preview} onClose={() => setPreview(null)} />}
      <ConfirmDialog open={!!confirm} title="Delete template" message="Delete this subscription template?" danger
        onConfirm={async () => { if (confirm) { try { await subApi.deleteTemplate(confirm); toast('success', 'Deleted'); qc.invalidateQueries({ queryKey: ['sub-templates'] }); } catch (e: any) { toast('error', e.message); } setConfirm(null); } }}
        onCancel={() => setConfirm(null)} />
    </div>
  );
}

const emptyTpl = {
  name: '', brand_name: 'AquaPanel', title: 'AquaPanel Subscription', profile_name: '{{email}}',
  description: 'AquaPanel VPN subscription', update_interval: 24, support_url: 'https://t.me/your_support',
  announcement: '', custom_headers: '', user_agent_rules: '', format: 'raw', is_default: false,
};

const TemplateModal: React.FC<any> = ({ mode, data, onClose, onSave }) => {
  const [f, setF] = useState<any>(mode === 'edit' ? { ...emptyTpl, ...data } : { ...emptyTpl });
  const upd = (p: any) => setF({ ...f, ...p });
  return (
    <Modal open onClose={onClose} title={mode === 'create' ? 'New Template' : 'Edit Template'} size="lg"
      footer={<><button className="btn-secondary" onClick={onClose}>Cancel</button><button className="btn-primary" onClick={() => onSave({ ...f, id: data?.id })}>Save</button></>}>
      <div className="grid grid-cols-2 gap-4">
        <Field label="Name"><input className="input" value={f.name} onChange={(e) => upd({ name: e.target.value })} /></Field>
        <Field label="Format">
          <select className="input" value={f.format} onChange={(e) => upd({ format: e.target.value })}>
            <option value="raw">Raw (base64)</option><option value="json">JSON</option><option value="clash">Clash / Mihomo</option>
          </select>
        </Field>
        <Field label="Brand Name"><input className="input" value={f.brand_name} onChange={(e) => upd({ brand_name: e.target.value })} /></Field>
        <Field label="Title"><input className="input" value={f.title} onChange={(e) => upd({ title: e.target.value })} /></Field>
        <Field label="Profile Name"><input className="input" value={f.profile_name} onChange={(e) => upd({ profile_name: e.target.value })} /></Field>
        <Field label="Update Interval (h)"><input type="number" className="input" value={f.update_interval} onChange={(e) => upd({ update_interval: +e.target.value })} /></Field>
        <Field label="Support URL"><input className="input" value={f.support_url} onChange={(e) => upd({ support_url: e.target.value })} /></Field>
        <Field label="Announcement"><input className="input" value={f.announcement} onChange={(e) => upd({ announcement: e.target.value })} /></Field>
        <div className="col-span-2"><Field label="Description"><textarea className="input min-h-20" value={f.description} onChange={(e) => upd({ description: e.target.value })} /></Field></div>
        <div className="col-span-2"><Field label="Custom Headers (JSON)" hint="e.g. {&quot;X-Note&quot;:&quot;AquaPanel&quot;}"><textarea className="input min-h-16 font-mono text-xs" value={f.custom_headers} onChange={(e) => upd({ custom_headers: e.target.value })} /></Field></div>
        <div className="col-span-2"><Field label="User-Agent Rules (JSON)" hint="Map UA substring to a format override"><textarea className="input min-h-16 font-mono text-xs" value={f.user_agent_rules} onChange={(e) => upd({ user_agent_rules: e.target.value })} /></Field></div>
        <label className="col-span-2 flex items-center gap-3 text-sm text-aqua-text">
          <input type="checkbox" className="accent-aqua-primary" checked={f.is_default} onChange={(e) => upd({ is_default: e.target.checked })} />
          Set as default for this format
        </label>
      </div>
    </Modal>
  );
};

const PreviewModal: React.FC<{ tpl: any; onClose: () => void }> = ({ tpl, onClose }) => {
  const [sample, setSample] = useState('');
  React.useEffect(() => {
    // Build a sample subscription output based on the template format
    const host = 'vpn.example.com';
    if (tpl.format === 'clash') {
      setSample(`# ${tpl.title || 'AquaPanel Subscription'}\nport: 7890\nsocks-port: 7891\nmode: rule\nproxies:\n  - name: "${tpl.brand_name}"\n    type: vless\n    server: ${host}\n    port: 443\n    uuid: sample-uuid\n    tls: true\nproxy-groups:\n  - name: AquaPanel\n    type: select\n    proxies: ["${tpl.brand_name}"]\nrules:\n  - MATCH,AquaPanel\n`);
    } else if (tpl.format === 'json') {
      setSample(JSON.stringify({ title: tpl.title, brand: tpl.brand_name, profile: tpl.profile_name, support: tpl.support_url, update: tpl.update_interval, announcement: tpl.announcement }, null, 2));
    } else {
      setSample(btoa(`vless://sample-uuid@${host}:443?type=tcp&security=tls#${encodeURIComponent(tpl.brand_name)}`));
    }
  }, [tpl]);
  return (
    <Modal open onClose={onClose} title={`Preview · ${tpl.name}`} size="lg"
      footer={<><button className="btn-secondary" onClick={() => navigator.clipboard.writeText(sample)}><Copy className="w-3.5 h-3.5" /> Copy</button><button className="btn-primary" onClick={onClose}>Close</button></>}>
      <div className="space-y-3">
        <div className="flex flex-wrap gap-2 text-xs">
          <Badge variant="aqua">{tpl.format}</Badge><Badge variant="muted">{tpl.update_interval}h</Badge>
          <Badge variant="muted">{tpl.brand_name}</Badge>
        </div>
        <pre className="rounded-xl bg-aqua-bg/80 p-4 text-xs font-mono text-aqua-text overflow-auto max-h-80">{sample}</pre>
      </div>
    </Modal>
  );
};
