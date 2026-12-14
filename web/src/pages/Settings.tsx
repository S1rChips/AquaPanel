import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Settings as SettingsIcon, Save, Palette, Server, Bell, Database, Shield, Globe, Save as SaveIcon, RefreshCw, CheckCircle2, XCircle, BookOpen, Terminal } from 'lucide-react';
import { settingsApi, systemApi } from '../api/client';
import { Field, Spinner, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';

const SECTIONS = [
  { key: 'general', label: 'General', icon: SettingsIcon, fields: [
    { key: 'app.name', label: 'Application name', type: 'text' },
    { key: 'app.subtitle', label: 'Subtitle', type: 'text' },
    { key: 'app.theme', label: 'Default theme', type: 'select', options: [['dark', 'Dark'], ['light', 'Light']] },
  ]},
  { key: 'branding', label: 'Branding', icon: Palette, fields: [
    { key: 'app.brand_color', label: 'Primary color', type: 'text' },
    { key: 'app.brand_secondary', label: 'Secondary color', type: 'text' },
    { key: 'app.brand_accent', label: 'Accent color', type: 'text' },
  ]},
  { key: 'subscription', label: 'Subscriptions', icon: Globe, fields: [
    { key: 'subscription.title', label: 'Default title', type: 'text' },
    { key: 'subscription.brand', label: 'Brand name', type: 'text' },
    { key: 'subscription.support', label: 'Support URL', type: 'text' },
    { key: 'subscription.path', label: 'Subscription path', type: 'text' },
    { key: 'subscription.update_interval', label: 'Update interval (h)', type: 'number' },
    { key: 'subscription.announce', label: 'Announcement', type: 'textarea' },
  ]},
  { key: 'xray', label: 'Xray', icon: Server, fields: [
    { key: 'xray.log_level', label: 'Log level', type: 'select', options: [['debug','debug'],['info','info'],['warning','warning'],['error','error'],['none','none']] },
    { key: 'xray.api_port', label: 'API port', type: 'number' },
    { key: 'xray.api_inbound_tag', label: 'API inbound tag', type: 'text' },
  ]},
  { key: 'security', label: 'Security', icon: Shield, fields: [
    { key: 'security.rate_limit', label: 'Rate limit (req/min)', type: 'number' },
    { key: 'security.session_ttl', label: 'Session TTL (s)', type: 'number' },
  ]},
  { key: 'payment', label: 'Payments', icon: Shield, fields: [
    { key: 'payment.methods', label: 'Methods (JSON)', type: 'textarea' },
    { key: 'payment.card_info', label: 'Card info', type: 'textarea' },
  ]},
  { key: 'backup', label: 'Backup', icon: Database, fields: [
    { key: 'backup.auto', label: 'Automatic backup', type: 'bool' },
    { key: 'backup.interval_hours', label: 'Interval (h)', type: 'number' },
    { key: 'backup.keep', label: 'Keep (count)', type: 'number' },
  ]},
];

export default function SettingsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const { data, isLoading } = useQuery({ queryKey: ['settings'], queryFn: () => settingsApi.list() });
  const [f, setF] = useState<Record<string, string>>({});
  const [section, setSection] = useState('general');
  React.useEffect(() => { if (data?.data) setF(data.data); }, [data]);

  const save = async () => {
    try { await settingsApi.update(f); toast('success', 'Settings saved'); qc.invalidateQueries({ queryKey: ['settings'] }); }
    catch (e: any) { toast('error', e.message); }
  };

  if (isLoading) return <Spinner className="w-6 h-6 text-aqua-primary" />;
  const active = SECTIONS.find((s) => s.key === section)!;

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Settings</h1><p className="text-sm text-aqua-muted">System configuration persisted in the database</p></div>
        <button className="btn-primary" onClick={save}><Save className="w-4 h-4" /> Save All</button>
      </div>

      <div className="grid gap-4 lg:grid-cols-4">
        <div className="card p-2 lg:col-span-1 h-fit">
          {SECTIONS.map((s) => {
            const Icon = s.icon;
            const activeCls = s.key === section ? 'bg-aqua-primary/10 text-aqua-primary border border-aqua-primary/30' : 'text-aqua-muted';
            return (
              <button key={s.key} onClick={() => setSection(s.key)} className={`nav-item w-full ${activeCls}`}>
                <Icon className="w-4 h-4" />{s.label}
              </button>
            );
          })}
        </div>

        <div className="card p-6 lg:col-span-3">
          <div className="mb-4 flex items-center gap-2"><active.icon className="w-5 h-5 text-aqua-primary" /><h2 className="text-base font-semibold text-aqua-text">{active.label}</h2></div>
          <div className="grid grid-cols-2 gap-4">
            {active.fields.map((field) => {
              const val = f[field.key] ?? '';
              if (field.type === 'bool') {
                return (
                  <div key={field.key} className="col-span-2 flex items-center gap-3">
                    <Toggle checked={val === 'true'} onChange={(v) => setF({ ...f, [field.key]: String(v) })} />
                    <span className="text-sm text-aqua-text">{field.label}</span>
                  </div>
                );
              }
              if (field.type === 'select') {
                return (
                  <Field key={field.key} label={field.label}>
                    <select className="input" value={val} onChange={(e) => setF({ ...f, [field.key]: e.target.value })}>
                      {field.options!.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
                    </select>
                  </Field>
                );
              }
              if (field.type === 'textarea') {
                return <div key={field.key} className="col-span-2"><Field label={field.label}><textarea className="input min-h-20" value={val} onChange={(e) => setF({ ...f, [field.key]: e.target.value })} /></Field></div>;
              }
              return <Field key={field.key} label={field.label}><input type={field.type === 'number' ? 'number' : 'text'} className="input" value={val} onChange={(e) => setF({ ...f, [field.key]: e.target.value })} /></Field>;
            })}
          </div>
          <div className="mt-5 flex justify-end"><button className="btn-primary" onClick={save}><SaveIcon className="w-4 h-4" /> Save</button></div>
        </div>
      </div>

      {/* Updates & API docs */}
      <UpdatesCard />
    </div>
  );
}

function UpdatesCard() {
  const toast = useToast();
  const [checking, setChecking] = useState(false);
  const [result, setResult] = useState<any>(null);

  const check = async () => {
    setChecking(true);
    try {
      const r = await systemApi.updateCheck();
      setResult(r?.data || null);
      if (r?.data?.update_available) toast('info', `Update available: ${r.data.latest}`);
      else if (!r?.data?.error) toast('success', 'You are on the latest version');
    } catch (e: any) {
      toast('error', e.message || 'Update check failed');
    } finally {
      setChecking(false);
    }
  };

  return (
    <div className="card p-5 reveal">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <div className="stat-icon bg-aqua-primary/10 text-aqua-primary"><RefreshCw className={`w-5 h-5 ${checking ? 'animate-spin' : ''}`} /></div>
          <div>
            <div className="text-sm font-semibold text-aqua-text">Updates & API</div>
            <div className="text-xs text-aqua-muted">Check GitHub Releases for a newer panel version</div>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          <a className="btn-secondary" href={systemApi.docsUrl} target="_blank" rel="noreferrer"><BookOpen className="w-4 h-4" /> API Docs</a>
          <button className="btn-primary" disabled={checking} onClick={check}><RefreshCw className="w-4 h-4" /> {checking ? 'Checking…' : 'Check for Updates'}</button>
        </div>
      </div>

      {result && (
        <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
          <div className="rounded-xl border border-aqua-border bg-aqua-bg/40 p-3"><div className="stat-label">Current</div><div className="text-sm font-semibold text-aqua-text mt-1">{result.current || '—'}</div></div>
          <div className="rounded-xl border border-aqua-border bg-aqua-bg/40 p-3"><div className="stat-label">Latest</div><div className="text-sm font-semibold text-aqua-text mt-1">{result.latest || (result.error ? 'unknown' : '—')}</div></div>
          <div className="rounded-xl border border-aqua-border bg-aqua-bg/40 p-3">
            <div className="stat-label">Status</div>
            <div className="text-sm font-semibold mt-1 flex items-center gap-1.5">
              {result.error ? <span className="text-amber-300">check failed</span>
                : result.update_available
                  ? <><XCircle className="w-4 h-4 text-amber-400" /><span className="text-amber-300">update available</span></>
                  : <><CheckCircle2 className="w-4 h-4 text-emerald-400" /><span className="text-emerald-300">up to date</span></>}
            </div>
          </div>
        </div>
      )}

      {result?.update_available && (
        <div className="mt-3 rounded-xl border border-amber-500/30 bg-amber-500/10 p-3 text-sm text-amber-200 flex items-start gap-2">
          <Terminal className="w-4 h-4 mt-0.5 shrink-0" />
          <span>Run <code className="text-amber-100">sudo aquapanel update</code> on the server (or use the release page: <a className="underline" href={result.url} target="_blank" rel="noreferrer">{result.url}</a>) — the service restarts automatically.</span>
        </div>
      )}
      {result?.error && (
        <div className="mt-3 text-xs text-aqua-muted">Could not reach GitHub ({result.error}). The panel works fine — try again later.</div>
      )}
    </div>
  );
}
