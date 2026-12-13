import React, { useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { HardDriveDownload, Plus, Download, Upload, ShieldCheck, FileWarning } from 'lucide-react';
import { backupApi, getToken } from '../api/client';
import { Badge, ConfirmDialog, EmptyState, Spinner } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtBytes, fmtDate } from '../api/format';

export default function BackupsPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const fileRef = useRef<HTMLInputElement>(null);
  const [confirm, setConfirm] = useState<null | { action: 'create' | 'restore'; file?: File }>(null);
  const { data: list, isLoading } = useQuery({ queryKey: ['backups'], queryFn: () => backupApi.list() });
  const items = list?.data || [];

  const create = async () => {
    try { await backupApi.create(); toast('success', 'Backup created'); qc.invalidateQueries({ queryKey: ['backups'] }); }
    catch (e: any) { toast('error', e.message); }
    setConfirm(null);
  };

  const restore = async () => {
    if (!confirm?.file) return;
    try {
      const fd = new FormData();
      fd.append('file', confirm.file);
      await backupApi.restore(fd);
      toast('success', 'Database restored. Restart the service to apply.');
    } catch (e: any) { toast('error', e.message); }
    setConfirm(null);
  };

  return (
    <div className="space-y-5">
      <div className="flex items-end justify-between">
        <div><h1 className="text-2xl font-semibold text-aqua-text">Backups</h1><p className="text-sm text-aqua-muted">Database snapshots and restore</p></div>
        <div className="flex gap-2">
          <button className="btn-secondary" onClick={() => fileRef.current?.click()}><Upload className="w-4 h-4" /> Restore</button>
          <button className="btn-primary" onClick={() => setConfirm({ action: 'create' })}><Plus className="w-4 h-4" /> Backup Now</button>
        </div>
        <input ref={fileRef} type="file" accept=".db,.sqlite,.bak" className="hidden" onChange={(e) => {
          const f = e.target.files?.[0]; if (f) setConfirm({ action: 'restore', file: f }); e.target.value = '';
        }} />
      </div>
      {isLoading ? <Spinner className="w-6 h-6 text-aqua-primary" /> : items.length === 0 ? (
        <div className="card"><EmptyState icon={<HardDriveDownload className="w-8 h-8" />} title="No backups" description="Create a manual backup or enable automatic backups in settings." /></div>
      ) : (
        <div className="card overflow-hidden">
          <div className="overflow-x-auto"><table className="w-full">
            <thead className="border-b border-aqua-border bg-aqua-bg/40"><tr>
              <th className="table-th">File</th><th className="table-th">Size</th><th className="table-th">Type</th>
              <th className="table-th">Source</th><th className="table-th">Created</th><th className="table-th text-right">Actions</th>
            </tr></thead>
            <tbody>
              {items.map((b: any) => (
                <tr key={b.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                  <td className="table-td font-mono text-xs">{b.path.split('/').pop()}</td>
                  <td className="table-td">{fmtBytes(b.size)}</td>
                  <td className="table-td"><Badge variant="aqua">{b.type}</Badge></td>
                  <td className="table-td">{b.auto ? <Badge variant="muted">auto</Badge> : <Badge variant="green">manual</Badge>}</td>
                  <td className="table-td text-xs text-aqua-muted">{fmtDate(b.created_at)}</td>
                  <td className="table-td text-right">
                    <a className="btn-ghost text-xs" href={backupApi.downloadUrl(b.id)} download><Download className="w-3.5 h-3.5" /> Download</a>
                  </td>
                </tr>
              ))}
            </tbody>
          </table></div>
        </div>
      )}
      <div className="card p-4 flex items-start gap-3">
        <ShieldCheck className="w-5 h-5 text-aqua-primary mt-0.5" />
        <div className="text-sm text-aqua-muted">
          <div className="text-aqua-text font-medium">Restore safety</div>
          <div className="mt-1">Before applying a backup, the current database is copied to <code className="text-aqua-text">aquapanel.db.bak</code>. SQLite magic is validated; corrupt files are rejected.</div>
        </div>
      </div>
      <ConfirmDialog open={!!confirm} title={confirm?.action === 'create' ? 'Create backup?' : 'Restore database?'}
        message={confirm?.action === 'create' ? 'A new database snapshot will be created.' : <span>This will overwrite the current database. The current database is saved as <code>.bak</code> first. You must restart the service to apply.<FileWarning className="inline w-3.5 h-3.5 ml-1" /></span>}
        danger={confirm?.action === 'restore'} confirmText={confirm?.action === 'create' ? 'Backup' : 'Restore'}
        onConfirm={confirm?.action === 'create' ? create : restore} onCancel={() => setConfirm(null)} />
    </div>
  );
}
