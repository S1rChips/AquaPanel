import React, { useEffect, useState } from 'react';
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom';
import {
  LayoutDashboard, Server, Users, Link2, Settings, Shield, CreditCard,
  Boxes, KeyRound, HardDriveDownload, ScrollText, Bot, Globe, LogOut,
  Menu, X, Search, Command, Bell, Cpu, ChevronRight, Droplet
} from 'lucide-react';
import clsx from 'clsx';
import { AuthProvider, useAuth } from './hooks/useAuth';
import { accountApi, dashboardApi } from './api/client';
import LoginPage from './pages/Login';
import DashboardPage from './pages/Dashboard';
import InboundsPage from './pages/Inbounds';
import ClientsPage from './pages/Clients';
import SubscriptionsPage from './pages/Subscriptions';
import SettingsPage from './pages/Settings';
import XrayPage from './pages/Xray';
import PackagesPage from './pages/Packages';
import OrdersPage from './pages/Orders';
import NodesPage from './pages/Nodes';
import CertificatesPage from './pages/Certificates';
import BackupsPage from './pages/Backups';
import LogsPage from './pages/Logs';
import TelegramPage from './pages/Telegram';
import AdminsPage from './pages/Admins';
import CommandPalette from './components/CommandPalette';
import { xrayApi } from './api/client';
import { useQuery } from '@tanstack/react-query';

const LiveStatusBadge: React.FC = () => {
  const [now, setNow] = useState(new Date());
  const { data } = useQuery({ queryKey: ['xray-status-mini'], queryFn: () => xrayApi.status(), refetchInterval: 5000 });
  const state = data?.data?.state || 'unknown';
  const running = state === 'running';
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(t);
  }, []);
  return (
    <div className="hidden items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated/60 px-3 py-2 text-xs sm:flex">
      <span className={`h-1.5 w-1.5 rounded-full ${running ? 'bg-emerald-400 animate-pulse' : 'bg-aqua-muted'}`} />
      <span className={running ? 'text-emerald-300' : 'text-aqua-muted'}>Xray {state}</span>
      <span className="text-aqua-border">·</span>
      <span className="font-mono text-aqua-muted tabular-nums">{now.toLocaleTimeString()}</span>
    </div>
  );
};

const NAV = [
  { section: 'Overview', items: [
    { to: '/', label: 'Dashboard', icon: LayoutDashboard },
    { to: '/xray', label: 'Xray Engine', icon: Cpu },
  ]},
  { section: 'Proxy', items: [
    { to: '/inbounds', label: 'Inbounds', icon: Server },
    { to: '/clients', label: 'Clients', icon: Users },
    { to: '/subscriptions', label: 'Subscriptions', icon: Link2 },
  ]},
  { section: 'Commerce', items: [
    { to: '/packages', label: 'Packages', icon: Boxes },
    { to: '/orders', label: 'Orders', icon: CreditCard },
  ]},
  { section: 'Infrastructure', items: [
    { to: '/nodes', label: 'Nodes', icon: Globe },
    { to: '/certificates', label: 'SSL / Domains', icon: Shield },
    { to: '/backups', label: 'Backups', icon: HardDriveDownload },
    { to: '/logs', label: 'Logs', icon: ScrollText },
  ]},
  { section: 'System', items: [
    { to: '/telegram', label: 'Telegram Bot', icon: Bot },
    { to: '/admins', label: 'Administrators', icon: KeyRound },
    { to: '/settings', label: 'Settings', icon: Settings },
  ]},
];

const Shell: React.FC = () => {
  const { user, loading, logout } = useAuth();
  const loc = useLocation();
  const nav = useNavigate();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [notifs, setNotifs] = useState<any[]>([]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (!user) return;
    dashboardApi.notifications().then((r) => setNotifs(r.data || [])).catch(() => {});
    const t = setInterval(() => dashboardApi.notifications().then((r) => setNotifs(r.data || [])).catch(() => {}), 30000);
    return () => clearInterval(t);
  }, [user]);

  if (loading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="animate-pulse text-aqua-primary"><Droplet className="w-10 h-10" /></div>
      </div>
    );
  }
  if (!user) return <LoginPage />;

  const unread = notifs.filter((n) => !n.read).length;

  return (
    <div className="flex h-screen overflow-hidden">
      {/* Sidebar */}
      <aside className={clsx(
        'fixed inset-y-0 left-0 z-40 w-64 transform border-r border-aqua-border/60 bg-aqua-surface/60 backdrop-blur-xl transition-transform lg:static lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full')}>
        <div className="flex h-16 items-center gap-2.5 border-b border-aqua-border/60 px-5">
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-aqua-gradient shadow-aqua relative overflow-hidden">
            <Droplet className="w-5 h-5 text-aqua-bg relative z-10" />
            <div className="absolute inset-0 bg-white/20 opacity-0 hover:opacity-100 transition-opacity" />
          </div>
          <div>
            <div className="text-sm font-bold gradient-text">AquaPanel</div>
            <div className="text-[10px] uppercase tracking-wider text-aqua-muted">Xray Control</div>
          </div>
          <button className="ml-auto text-aqua-muted lg:hidden" onClick={() => setSidebarOpen(false)}>
            <X className="w-5 h-5" />
          </button>
        </div>
        <nav className="flex-1 space-y-5 overflow-y-auto px-3 py-4">
          {NAV.map((group) => (
            <div key={group.section}>
              <div className="px-3 pb-1.5 text-[10px] font-semibold uppercase tracking-wider text-aqua-muted/70">{group.section}</div>
              <div className="space-y-0.5">
                {group.items.map((it) => {
                  const active = loc.pathname === it.to;
                  const Icon = it.icon;
                  return (
                    <button key={it.to} onClick={() => { nav(it.to); setSidebarOpen(false); }}
                      className={clsx('nav-item w-full', active && 'nav-item-active')}>
                      <Icon className="w-4 h-4" />
                      <span>{it.label}</span>
                      {active && <ChevronRight className="ml-auto w-3.5 h-3.5" />}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </nav>
        <div className="border-t border-aqua-border/60 p-3">
          <div className="flex items-center gap-3 rounded-xl bg-aqua-elevated/60 p-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-aqua-primary/15 text-aqua-primary text-sm font-semibold">
              {user.username?.[0]?.toUpperCase() || 'A'}
            </div>
            <div className="min-w-0 flex-1">
              <div className="truncate text-sm font-medium text-aqua-text">{user.username}</div>
              <div className="text-[11px] text-aqua-muted capitalize">{user.role}</div>
            </div>
            <button onClick={logout} className="text-aqua-muted hover:text-red-300" title="Sign out">
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </aside>

      {sidebarOpen && <div className="fixed inset-0 z-30 bg-black/50 lg:hidden" onClick={() => setSidebarOpen(false)} />}

      {/* Main */}
      <div className="flex flex-1 flex-col overflow-hidden">
        <header className="flex h-16 items-center gap-3 border-b border-aqua-border/60 bg-aqua-surface/40 px-4 backdrop-blur-xl lg:px-6">
          <button className="text-aqua-muted lg:hidden" onClick={() => setSidebarOpen(true)}>
            <Menu className="w-5 h-5" />
          </button>
          <button onClick={() => setPaletteOpen(true)}
            className="group flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-bg/60 px-3 py-2 text-sm text-aqua-muted hover:border-aqua-primary/40 hover:text-aqua-text transition w-full max-w-md">
            <Search className="w-4 h-4" />
            <span>Search or jump to…</span>
            <span className="ml-auto flex items-center gap-1 rounded-md border border-aqua-border px-1.5 py-0.5 text-[10px]">
              <Command className="w-3 h-3" />K
            </span>
          </button>
          <div className="ml-auto flex items-center gap-1.5">
            <div className="relative">
              <button onClick={() => setNotifOpen((v) => !v)} className="relative rounded-xl p-2.5 text-aqua-muted hover:bg-aqua-elevated hover:text-aqua-text">
                <Bell className="w-4.5 h-4.5" />
                {unread > 0 && <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-aqua-primary shadow-aqua" />}
              </button>
              {notifOpen && (
                <div className="absolute right-0 mt-2 w-80 card-elevated z-50 p-2">
                  <div className="px-3 py-2 text-xs font-semibold uppercase tracking-wider text-aqua-muted">Notifications</div>
                  <div className="max-h-80 overflow-y-auto">
                    {notifs.length === 0 && <div className="px-3 py-6 text-center text-sm text-aqua-muted">No notifications</div>}
                    {notifs.map((n) => (
                      <div key={n.id} className="rounded-lg px-3 py-2 hover:bg-aqua-elevated">
                        <div className="text-sm font-medium text-aqua-text">{n.title}</div>
                        <div className="text-xs text-aqua-muted">{n.body}</div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
            <LiveStatusBadge />
          </div>
        </header>

        <main className="flex-1 overflow-y-auto p-4 lg:p-6">
          <Routes>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/xray" element={<XrayPage />} />
            <Route path="/inbounds" element={<InboundsPage />} />
            <Route path="/clients" element={<ClientsPage />} />
            <Route path="/subscriptions" element={<SubscriptionsPage />} />
            <Route path="/packages" element={<PackagesPage />} />
            <Route path="/orders" element={<OrdersPage />} />
            <Route path="/nodes" element={<NodesPage />} />
            <Route path="/certificates" element={<CertificatesPage />} />
            <Route path="/backups" element={<BackupsPage />} />
            <Route path="/logs" element={<LogsPage />} />
            <Route path="/telegram" element={<TelegramPage />} />
            <Route path="/admins" element={<AdminsPage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="*" element={<Navigate to="/" />} />
          </Routes>
        </main>
      </div>

      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  );
};

export default function App() {
  return (
    <AuthProvider>
      <Shell />
    </AuthProvider>
  );
}
