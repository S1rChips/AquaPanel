import React, { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import {
  Cpu, MemoryStick, HardDrive, ArrowUp, ArrowDown, Wifi, Server, Users, UserCheck,
  UserX, CircleDot, Activity, Zap
} from 'lucide-react';
import {
  Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from 'recharts';
import { dashboardApi, xrayApi } from '../api/client';
import { StatCard, Spinner } from '../components/ui';
import { fmtBytes, fmtBytesRate, fmtDuration, fmtPct, fmtRelative } from '../api/format';

interface MetricSnap {
  ts: string; cpu: number; mem_used: number; mem_total: number;
  net_sent_rate: number; net_recv_rate: number; uptime: number; host: string; os: string;
}

export default function DashboardPage() {
  const { data: dash, refetch } = useQuery({ queryKey: ['dashboard'], queryFn: () => dashboardApi.get(), refetchInterval: 5000 });
  const { data: acts } = useQuery({ queryKey: ['activities'], queryFn: () => dashboardApi.activities(10) });
  const [snap, setSnap] = useState<MetricSnap | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const ws = new WebSocket(`${proto}//${location.host}/api/metrics/stream`);
    wsRef.current = ws;
    ws.onmessage = (e) => {
      try { setSnap(JSON.parse(e.data)); } catch {}
    };
    return () => ws.close();
  }, []);

  const sys = snap || dash?.data?.system;
  const chart = dash?.data?.traffic_chart || [];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="reveal">
          <h1 className="text-3xl font-bold">
            <span className="gradient-text">Dashboard</span>
          </h1>
          <p className="text-sm text-aqua-muted">Real-time server and Xray telemetry</p>
        </div>
        <div className="flex items-center gap-2 rounded-full border border-aqua-primary/30 bg-aqua-primary/5 px-3 py-1.5 text-xs text-aqua-primary">
          <span className="relative flex h-2 w-2">
            <span className="absolute inline-flex h-full w-full rounded-full bg-aqua-primary opacity-75 animate-ping" />
            <span className="relative inline-flex h-2 w-2 rounded-full bg-aqua-primary" />
          </span>
          Live · {sys?.host || 'localhost'} · {sys?.os || 'linux'}
        </div>
      </div>

      {/* Top stats */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <StatCard label="CPU Usage" value={fmtPct(sys?.cpu || 0)} icon={<Cpu className="w-5 h-5" />} trend={`${(snap?.cpu_per_core?.length || sys?.core_count || 1)} cores`} />
        <StatCard label="Memory" value={fmtBytes(sys?.mem_used)} icon={<MemoryStick className="w-5 h-5" />} trend={`of ${fmtBytes(sys?.mem_total)}`} accent="green" />
        <StatCard label="Disk" value={fmtBytes(sys?.disk_used)} icon={<HardDrive className="w-5 h-5" />} trend={`of ${fmtBytes(sys?.disk_total)}`} accent="amber" />
        <StatCard label="Uptime" value={fmtDuration(sys?.uptime || 0)} icon={<Activity className="w-5 h-5" />} trend="server" />
      </div>

      {/* Network + Xray */}
      <div className="grid gap-4 lg:grid-cols-3">
        <div className="card p-5 lg:col-span-2">
          <div className="mb-4 flex items-center justify-between">
            <div>
              <h2 className="text-base font-semibold text-aqua-text">Network Traffic</h2>
              <p className="text-xs text-aqua-muted">Hourly aggregate over 24h</p>
            </div>
            <div className="flex gap-4 text-xs">
              <div className="flex items-center gap-1.5"><ArrowUp className="w-3.5 h-3.5 text-aqua-primary" /> <span className="text-aqua-muted">Upload</span></div>
              <div className="flex items-center gap-1.5"><ArrowDown className="w-3.5 h-3.5 text-emerald-400" /> <span className="text-aqua-muted">Download</span></div>
            </div>
          </div>
          <ResponsiveContainer width="100%" height={220}>
            <AreaChart data={chart}>
              <defs>
                <linearGradient id="up" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#00E5D4" stopOpacity={0.5} />
                  <stop offset="100%" stopColor="#00E5D4" stopOpacity={0} />
                </linearGradient>
                <linearGradient id="down" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#18F0C8" stopOpacity={0.4} />
                  <stop offset="100%" stopColor="#18F0C8" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid stroke="#203642" strokeDasharray="3 3" vertical={false} />
              <XAxis dataKey="ts" tick={{ fill: '#8499A5', fontSize: 11 }} stroke="#203642"
                tickFormatter={(v) => (v || '').split(' ')[1] || ''} />
              <YAxis tick={{ fill: '#8499A5', fontSize: 11 }} stroke="#203642"
                tickFormatter={(v) => fmtBytes(v, 0)} width={60} />
              <Tooltip
                contentStyle={{ background: '#101923', border: '1px solid #203642', borderRadius: 12, color: '#F0FAFA' }}
                formatter={(v: any) => fmtBytes(v)} />
              <Area type="monotone" dataKey="up" stroke="#00E5D4" strokeWidth={2} fill="url(#up)" />
              <Area type="monotone" dataKey="down" stroke="#18F0C8" strokeWidth={2} fill="url(#down)" />
            </AreaChart>
          </ResponsiveContainer>
        </div>

        <div className="card p-5">
          <h2 className="mb-4 text-base font-semibold text-aqua-text">Network Rate</h2>
          <div className="space-y-4">
            <RateRow icon={<ArrowUp className="w-4 h-4 text-aqua-primary" />} label="Upload" value={fmtBytesRate(snap?.net_sent_rate || 0)} pct={Math.min(100, (snap?.net_sent_rate || 0) / 1e8 * 100)} color="#00E5D4" />
            <RateRow icon={<ArrowDown className="w-4 h-4 text-emerald-400" />} label="Download" value={fmtBytesRate(snap?.net_recv_rate || 0)} pct={Math.min(100, (snap?.net_recv_rate || 0) / 1e8 * 100)} color="#18F0C8" />
            <div className="border-t border-aqua-border pt-3 text-xs text-aqua-muted">
              <div className="flex justify-between py-0.5"><span>Total sent</span><span className="text-aqua-text">{fmtBytes(sys?.net_total_sent)}</span></div>
              <div className="flex justify-between py-0.5"><span>Total received</span><span className="text-aqua-text">{fmtBytes(sys?.net_total_recv)}</span></div>
              <div className="flex justify-between py-0.5"><span>Load (1m)</span><span className="text-aqua-text">{sys?.load1?.toFixed(2) || '—'}</span></div>
            </div>
          </div>
        </div>
      </div>

      {/* Clients + Xray status */}
      <div className="grid gap-4 lg:grid-cols-4">
        <StatCard label="Inbounds" value={dash?.data?.inbounds ?? 0} icon={<Server className="w-5 h-5" />} accent="primary" />
        <StatCard label="Total Clients" value={dash?.data?.clients ?? 0} icon={<Users className="w-5 h-5" />} accent="primary" />
        <StatCard label="Active Clients" value={dash?.data?.active_clients ?? 0} icon={<UserCheck className="w-5 h-5" />} accent="green" />
        <StatCard label="Expired" value={dash?.data?.expired_clients ?? 0} icon={<UserX className="w-5 h-5" />} accent="red" />
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="card p-5">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold text-aqua-text">Xray Engine</h2>
            <span className={`badge ${dash?.data?.xray_state === 'running' ? 'badge-green' : 'badge-red'}`}>
              {dash?.data?.xray_state || 'unknown'}
            </span>
          </div>
          <div className="mt-4 space-y-2 text-sm">
            <div className="flex justify-between"><span className="text-aqua-muted">PID</span><span className="text-aqua-text font-mono">{dash?.data?.xray_pid || '—'}</span></div>
            <div className="flex justify-between"><span className="text-aqua-muted">Uptime</span><span className="text-aqua-text">{fmtDuration(dash?.data?.xray_uptime || 0)}</span></div>
            <div className="flex justify-between"><span className="text-aqua-muted">Total Upload</span><span className="text-aqua-text">{fmtBytes(dash?.data?.total_up)}</span></div>
            <div className="flex justify-between"><span className="text-aqua-muted">Total Download</span><span className="text-aqua-text">{fmtBytes(dash?.data?.total_down)}</span></div>
          </div>
        </div>

        <div className="card p-5 lg:col-span-2">
          <h2 className="mb-3 text-base font-semibold text-aqua-text">Recent Activity</h2>
          <div className="space-y-1 max-h-72 overflow-y-auto">
            {(!acts?.data || acts.data.length === 0) && <div className="text-sm text-aqua-muted py-6 text-center">No recent activity</div>}
            {(acts?.data || []).map((a: any) => (
              <div key={a.id} className="flex items-start gap-3 rounded-lg px-2 py-2 hover:bg-aqua-elevated/60">
                <div className="mt-0.5 rounded-lg bg-aqua-primary/10 p-1.5 text-aqua-primary"><Zap className="w-3.5 h-3.5" /></div>
                <div className="flex-1 min-w-0">
                  <div className="text-sm text-aqua-text">
                    <span className="font-medium">{a.action}</span>
                    {a.resource && <span className="text-aqua-muted"> · {a.resource}</span>}
                  </div>
                  {a.details && <div className="text-xs text-aqua-muted truncate">{a.details}</div>}
                </div>
                <div className="text-[11px] text-aqua-muted whitespace-nowrap">{fmtRelative(a.created_at)}</div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

const RateRow: React.FC<{ icon: React.ReactNode; label: string; value: string; pct: number; color: string }> = ({ icon, label, value, pct, color }) => (
  <div>
    <div className="mb-1.5 flex items-center justify-between text-sm">
      <div className="flex items-center gap-2 text-aqua-muted">{icon}{label}</div>
      <div className="font-mono text-aqua-text">{value}</div>
    </div>
    <div className="h-1.5 w-full overflow-hidden rounded-full bg-aqua-elevated">
      <motion.div className="h-full rounded-full" style={{ background: color }}
        animate={{ width: `${pct}%` }} transition={{ duration: 0.5 }} />
    </div>
  </div>
);
