import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Cpu, Play, Square, RotateCcw, FileCheck2, RefreshCw, Terminal, Activity, Zap, Download
} from 'lucide-react';
import { xrayApi } from '../api/client';
import { Badge, ConfirmDialog, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDuration } from '../api/format';

export default function XrayPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const { data: status } = useQuery({ queryKey: ['xray-status'], queryFn: () => xrayApi.status(), refetchInterval: 3000 });
  const { data: logs } = useQuery({ queryKey: ['xray-logs'], queryFn: () => xrayApi.logs() });
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState<null | { action: () => Promise<any>; label: string }>(null);

  const run = async (fn: () => Promise<any>, label: string) => {
    setBusy(true);
    try {
      await fn();
      toast('success', `${label} succeeded`);
      qc.invalidateQueries({ queryKey: ['xray-status'] });
      qc.invalidateQueries({ queryKey: ['xray-logs'] });
    } catch (e: any) {
      toast('error', e?.message || `${label} failed`);
    } finally {
      setBusy(false);
      setConfirm(null);
    }
  };

  const s = status?.data || {};
  const state = s.state || 'unknown';
  const stateVariant = state === 'running' ? 'green' : state === 'stopped' ? 'muted' : 'red';

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-aqua-text">Xray Engine</h1>
        <p className="text-sm text-aqua-muted">Process supervision, configuration and log inspection</p>
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="card p-5 lg:col-span-2">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="rounded-xl bg-aqua-primary/10 p-3 text-aqua-primary"><Cpu className="w-6 h-6" /></div>
              <div>
                <div className="text-base font-semibold text-aqua-text">Process Status</div>
                <div className="text-xs text-aqua-muted">{s.binary}</div>
              </div>
            </div>
            <Badge variant={stateVariant as any}>
              <span className={`h-1.5 w-1.5 rounded-full ${state === 'running' ? 'bg-emerald-400 animate-pulse' : 'bg-aqua-muted'}`} />
              {state}
            </Badge>
          </div>
          <div className="mt-5 grid grid-cols-2 gap-4 text-sm sm:grid-cols-4">
            <Stat label="PID" value={s.pid || '—'} mono />
            <Stat label="Uptime" value={fmtDuration(s.uptime_s || 0)} />
            <Stat label="State" value={state} />
            <Stat label="Config" value={s.config?.split('/').pop() || 'config.json'} />
          </div>
          <div className="mt-5 flex flex-wrap gap-2">
            <button className="btn-primary" disabled={busy || state === 'running'} onClick={() => run(xrayApi.start, 'Start')}>
              <Play className="w-4 h-4" /> Start
            </button>
            <button className="btn-secondary" disabled={busy || state !== 'running'}
              onClick={() => setConfirm({ action: () => xrayApi.stop(), label: 'Stop' })}>
              <Square className="w-4 h-4" /> Stop
            </button>
            <button className="btn-secondary" disabled={busy}
              onClick={() => setConfirm({ action: () => xrayApi.restart(), label: 'Restart' })}>
              <RotateCcw className="w-4 h-4" /> Restart
            </button>
            <button className="btn-secondary" disabled={busy} onClick={() => run(xrayApi.validate, 'Validate')}>
              <FileCheck2 className="w-4 h-4" /> Validate
            </button>
            <button className="btn-secondary" disabled={busy} onClick={() => run(xrayApi.regenerate, 'Regenerate')}>
              <RefreshCw className="w-4 h-4" /> Regenerate
            </button>
            <button className="btn-secondary" disabled={busy} onClick={() => run(xrayApi.install, 'Install Xray')}>
              <Download className="w-4 h-4" /> Install Xray
            </button>
            {busy && <Spinner className="w-4 h-4 text-aqua-primary" />}
          </div>
        </div>

        <div className="card p-5">
          <h2 className="text-base font-semibold text-aqua-text">Quick Reference</h2>
          <div className="mt-3 space-y-2 text-sm">
            <div className="flex items-start gap-2 text-aqua-muted"><Zap className="w-4 h-4 text-aqua-primary mt-0.5" />
              <span>Config is regenerated from the database on every inbound or client change.</span>
            </div>
            <div className="flex items-start gap-2 text-aqua-muted"><Activity className="w-4 h-4 text-aqua-primary mt-0.5" />
              <span>If xray is running, regenerating applies and restarts the process automatically.</span>
            </div>
            <div className="flex items-start gap-2 text-aqua-muted"><FileCheck2 className="w-4 h-4 text-aqua-primary mt-0.5" />
              <span>Validate runs <code className="text-aqua-text">xray -test -c</code> against the current config file.</span>
            </div>
          </div>
        </div>
      </div>

      <div className="card p-0 overflow-hidden">
        <div className="flex items-center justify-between border-b border-aqua-border px-5 py-3">
          <div className="flex items-center gap-2">
            <Terminal className="w-4 h-4 text-aqua-primary" />
            <h2 className="text-sm font-semibold text-aqua-text">Xray Logs</h2>
          </div>
          <button className="btn-ghost text-xs" onClick={() => qc.invalidateQueries({ queryKey: ['xray-logs'] })}>
            <RefreshCw className="w-3.5 h-3.5" /> Refresh
          </button>
        </div>
        <pre className="max-h-96 overflow-auto bg-aqua-bg/80 p-4 text-xs leading-relaxed text-aqua-muted font-mono">
{logs?.data?.logs || 'No logs yet. Start Xray to capture output.'}
        </pre>
      </div>

      <ConfirmDialog
        open={!!confirm}
        title={confirm?.label + ' Xray?'}
        message={confirm?.label === 'Stop' ? 'Active connections will be dropped. Continue?' : 'The Xray process will be restarted. Continue?'}
        confirmText={confirm?.label}
        onConfirm={() => confirm && run(confirm.action, confirm.label)}
        onCancel={() => setConfirm(null)}
        danger={confirm?.label === 'Stop'}
      />
    </div>
  );
}

const Stat: React.FC<{ label: string; value: React.ReactNode; mono?: boolean }> = ({ label, value, mono }) => (
  <div>
    <div className="text-xs text-aqua-muted uppercase tracking-wider">{label}</div>
    <div className={`mt-1 text-sm text-aqua-text ${mono ? 'font-mono' : ''}`}>{value}</div>
  </div>
);
