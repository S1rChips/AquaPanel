import React, { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Bot, Save, Users, MessageSquare } from 'lucide-react';
import { telegramApi } from '../api/client';
import { Badge, Field, Spinner, Toggle } from '../components/ui';
import { useToast } from '../components/Toast';
import { fmtDate } from '../api/format';

export default function TelegramPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const { data: settings } = useQuery({ queryKey: ['bot-settings'], queryFn: () => telegramApi.settings() });
  const { data: users } = useQuery({ queryKey: ['bot-users'], queryFn: () => telegramApi.users() });
  const [f, setF] = useState<Record<string, string>>({});
  React.useEffect(() => { if (settings?.data) setF(settings.data); }, [settings]);

  const save = async () => {
    try { await telegramApi.updateSettings(f); toast('success', 'Bot settings saved'); qc.invalidateQueries({ queryKey: ['bot-settings'] }); }
    catch (e: any) { toast('error', e.message); }
  };

  return (
    <div className="space-y-5">
      <div><h1 className="text-2xl font-semibold text-aqua-text">Telegram Bot</h1><p className="text-sm text-aqua-muted">Sales automation and customer management</p></div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="card p-5 lg:col-span-2">
          <div className="flex items-center gap-2 mb-4"><Bot className="w-5 h-5 text-aqua-primary" /><h2 className="text-base font-semibold text-aqua-text">Bot Configuration</h2></div>
          <div className="grid grid-cols-2 gap-4">
            <Field label="Bot Token" hint="From @BotFather"><input type="password" className="input font-mono text-xs" value={f.token || ''} onChange={(e) => setF({ ...f, token: e.target.value })} /></Field>
            <Field label="Bot Username"><input className="input" value={f.username || ''} onChange={(e) => setF({ ...f, username: e.target.value })} placeholder="@aqua_shop_bot" /></Field>
            <Field label="Admin IDs (comma)"><input className="input" value={f.admin_ids || ''} onChange={(e) => setF({ ...f, admin_ids: e.target.value })} placeholder="12345,67890" /></Field>
            <Field label="Support contact"><input className="input" value={f.support_contact || ''} onChange={(e) => setF({ ...f, support_contact: e.target.value })} /></Field>
            <Field label="Card number (card-to-card)"><input className="input font-mono text-xs" value={f.card_number || ''} onChange={(e) => setF({ ...f, card_number: e.target.value })} /></Field>
            <Field label="Card holder"><input className="input" value={f.card_holder || ''} onChange={(e) => setF({ ...f, card_holder: e.target.value })} /></Field>
            <Field label="Welcome message"><textarea className="input min-h-20" value={f.welcome_message || ''} onChange={(e) => setF({ ...f, welcome_message: e.target.value })} /></Field>
            <Field label="Channel URL"><input className="input" value={f.channel_url || ''} onChange={(e) => setF({ ...f, channel_url: e.target.value })} /></Field>
          </div>
          <div className="mt-4 flex items-center gap-3">
            <Toggle checked={f.enabled === 'true'} onChange={(v) => setF({ ...f, enabled: String(v) })} />
            <span className="text-sm text-aqua-text">Enable bot polling</span>
          </div>
          <div className="mt-4 flex justify-end"><button className="btn-primary" onClick={save}><Save className="w-4 h-4" /> Save Settings</button></div>
        </div>

        <div className="card p-5">
          <div className="flex items-center gap-2 mb-4"><MessageSquare className="w-5 h-5 text-aqua-primary" /><h2 className="text-base font-semibold text-aqua-text">Bot Commands</h2></div>
          <div className="space-y-2 text-sm">
            <Cmd cmd="/start" desc="Start the bot" />
            <Cmd cmd="/shop" desc="Browse packages" />
            <Cmd cmd="/plans" desc="List available plans" />
            <Cmd cmd="/buy" desc="Purchase a package" />
            <Cmd cmd="/myaccount" desc="View account info" />
            <Cmd cmd="/myservices" desc="Active subscriptions" />
            <Cmd cmd="/renew" desc="Renew a service" />
            <Cmd cmd="/support" desc="Contact support" />
            <Cmd cmd="/admin" desc="Admin panel (admins)" />
          </div>
        </div>
      </div>

      <div className="card overflow-hidden">
        <div className="flex items-center gap-2 border-b border-aqua-border px-5 py-3"><Users className="w-4 h-4 text-aqua-primary" /><h2 className="text-sm font-semibold text-aqua-text">Telegram Customers</h2></div>
        {!users?.data || users.data.length === 0 ? (
          <div className="px-5 py-8 text-center text-sm text-aqua-muted">No Telegram users yet</div>
        ) : (
          <div className="overflow-x-auto"><table className="w-full">
            <thead className="border-b border-aqua-border bg-aqua-bg/40"><tr>
              <th className="table-th">User</th><th className="table-th">Username</th><th className="table-th">Client</th><th className="table-th">Admin</th><th className="table-th">Joined</th>
            </tr></thead>
            <tbody>
              {users.data.map((u: any) => (
                <tr key={u.id} className="border-b border-aqua-border/40 hover:bg-aqua-elevated/30">
                  <td className="table-td">{u.first_name} {u.last_name}</td>
                  <td className="table-td text-aqua-muted">@{u.username || '—'}</td>
                  <td className="table-td">#{u.client_id || '—'}</td>
                  <td className="table-td">{u.is_admin ? <Badge variant="aqua">admin</Badge> : <Badge variant="muted">user</Badge>}</td>
                  <td className="table-td text-xs text-aqua-muted">{fmtDate(u.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table></div>
        )}
      </div>
    </div>
  );
}

const Cmd: React.FC<{ cmd: string; desc: string }> = ({ cmd, desc }) => (
  <div className="flex items-center justify-between rounded-lg px-3 py-2 hover:bg-aqua-elevated/60">
    <code className="text-xs text-aqua-primary font-mono">{cmd}</code>
    <span className="text-xs text-aqua-muted">{desc}</span>
  </div>
);
