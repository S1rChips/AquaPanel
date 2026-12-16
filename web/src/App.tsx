import React, { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useI18n } from './i18n';
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom';
import {
  LayoutDashboard, Server, Users, Link2, Settings, Shield, CreditCard,
  Boxes, KeyRound, HardDriveDownload, ScrollText, Bot, Globe, LogOut,
  Menu, X, Search, Command, Bell, Cpu, ChevronRight, Droplet,
  Heart, Copy, Check, Bitcoin, ExternalLink, Wallet, Globe as GlobeIcon
} from 'lucide-react';
import clsx from 'clsx';
import { AuthProvider, useAuth } from './hooks/useAuth';
import { accountApi, dashboardApi, xrayApi } from './api/client';
import LoginPage from './pages/Login';
import DashboardPage from './pages/Dashboard';
import InboundsPage from './pages/Inbounds';
import OutboundsPage from './pages/Outbounds';
import RoutingPage from './pages/Routing';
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
import LanguageSelector from './components/LanguageSelector';

const DONATION_WALLETS = {
  TON: {
    name: 'Toncoin',
    symbol: 'TON',
    address: 'UQA0ql9HVIbdIEAvEu6drDXbQ4OCe3Hq0l66S0wVZZ2OWS87',
    color: 'text-sky-400',
    network: 'TON Network'
  },
  BTC: {
    name: 'Bitcoin',
    symbol: 'BTC',
    address: '1QiXA3ou3Fu6u9VMH3zaqz84qhvRQTsPK',
    color: 'text-orange-400',
    network: 'Bitcoin Network'
  },
  USDT: {
    name: 'Tether',
    symbol: 'USDT',
    address: 'TBhDqmBd69g1cK16SiUaWBurD8xsDBnxZH',
    color: 'text-emerald-400',
    network: 'TRC20'
  }
};

const LiveStatusBadge: React.FC = () => {
  const { t } = useI18n();
  const [now, setNow] = useState(new Date());

  const { data } = useQuery({
    queryKey: ['xray-status-mini'],
    queryFn: () => xrayApi.status(),
    refetchInterval: 5000
  });

  const state = data?.data?.state || 'unknown';
  const running = state === 'running';

  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(t);
  }, []);

  return (
    <div className="hidden items-center gap-2 rounded-xl border border-aqua-border bg-aqua-elevated/60 px-3 py-2 text-xs sm:flex">
      <span className={`h-1.5 w-1.5 rounded-full ${running ? 'bg-emerald-400 animate-pulse' : 'bg-aqua-muted'}`} />
      <span className={running ? 'text-emerald-300' : 'text-aqua-muted'}>{t('common.xray')} {state}</span>
      <span className="text-aqua-border">·</span>
      <span className="font-mono text-aqua-muted tabular-nums">{now.toLocaleTimeString()}</span>
    </div>
  );
};

const DonationModal: React.FC<{ onClose: () => void }> = ({ onClose }) => {
  const { t } = useI18n();
  const [selected, setSelected] = useState<keyof typeof DONATION_WALLETS>('TON');
  const [copied, setCopied] = useState(false);

  const wallet = DONATION_WALLETS[selected];

  const copyAddress = async () => {
    if (!wallet.address || wallet.address.startsWith('YOUR_')) return;

    try {
      await navigator.clipboard.writeText(wallet.address);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-[100] flex items-center justify-center bg-black/70 p-4 backdrop-blur-sm"
      onClick={onClose}
    >
      <div
        className="w-full max-w-md overflow-hidden rounded-2xl border border-aqua-border bg-aqua-surface shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-aqua-border p-5">
          <div>
            <div className="flex items-center gap-2 text-lg font-bold text-aqua-text">
              <Heart className="h-5 w-5 text-pink-400" />
              {t('donation.title')}
            </div>
            <p className="mt-1 text-xs text-aqua-muted">
              {t('donation.subtitle')}
            </p>
          </div>

          <button onClick={onClose} className="rounded-lg p-2 text-aqua-muted hover:bg-aqua-elevated">
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="grid grid-cols-3 gap-2 p-5">
          {(Object.keys(DONATION_WALLETS) as Array<keyof typeof DONATION_WALLETS>).map((key) => {
            const item = DONATION_WALLETS[key];

            return (
              <button
                key={key}
                onClick={() => {
                  setSelected(key);
                  setCopied(false);
                }}
                className={clsx(
                  'rounded-xl border p-3 text-center transition',
                  selected === key
                    ? 'border-aqua-primary bg-aqua-primary/10'
                    : 'border-aqua-border bg-aqua-elevated/40 hover:border-aqua-primary/40'
                )}
              >
                <div className={clsx('text-sm font-bold', item.color)}>
                  {item.symbol}
                </div>
                <div className="mt-1 text-[10px] text-aqua-muted">
                  {item.name}
                </div>
              </button>
            );
          })}
        </div>

        <div className="px-5 pb-5">
          <div className="mb-2 flex items-center justify-between">
            <span className="text-xs font-medium text-aqua-muted">{t('donation.walletAddress')}</span>
            <span className="text-[10px] text-aqua-primary">{wallet.network}</span>
          </div>

          <div className="rounded-xl border border-aqua-border bg-aqua-bg p-3">
            <div className="break-all font-mono text-xs leading-6 text-aqua-text">
              {wallet.address}
            </div>
          </div>

          <button
            onClick={copyAddress}
            disabled={wallet.address.startsWith('YOUR_')}
            className="mt-3 flex w-full items-center justify-center gap-2 rounded-xl bg-aqua-primary px-4 py-3 text-sm font-semibold text-aqua-bg transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {copied ? (
              <>
                <Check className="h-4 w-4" />
                {t('donation.copied')}
              </>
            ) : (
              <>
                <Copy className="h-4 w-4" />
                {t('donation.copyAddress')}
              </>
            )}
          </button>

          <p className="mt-3 text-center text-[10px] leading-5 text-aqua-muted">
            {t('donation.networkWarning')}
          </p>
        </div>
      </div>
    </div>
  );
};

const NAV = (t: (key: string) => string) => [
  {
    section: t('navigation.overview'),
    items: [
      { to: '/', label: t('navigation.dashboard'), icon: LayoutDashboard },
      { to: '/xray', label: t('navigation.xrayEngine'), icon: Cpu },
    ]
  },
  {
    section: t('navigation.proxy'),
    items: [
      { to: '/inbounds', label: t('navigation.inbounds'), icon: Server },
      { to: '/outbounds', label: t('navigation.outbounds'), icon: GlobeIcon },
      { to: '/routing', label: t('navigation.routingRules'), icon: Link2 },
      { to: '/clients', label: t('navigation.clients'), icon: Users },
      { to: '/subscriptions', label: t('navigation.subscriptions'), icon: Link2 },
    ]
  },
  {
    section: t('navigation.commerce'),
    items: [
      { to: '/packages', label: t('navigation.packages'), icon: Boxes },
      { to: '/orders', label: t('navigation.orders'), icon: CreditCard },
    ]
  },
  {
    section: t('navigation.infrastructure'),
    items: [
      { to: '/nodes', label: t('navigation.nodes'), icon: GlobeIcon },
      { to: '/certificates', label: t('navigation.certificates'), icon: Shield },
      { to: '/backups', label: t('navigation.backups'), icon: HardDriveDownload },
      { to: '/logs', label: t('navigation.logs'), icon: ScrollText },
    ]
  },
  {
    section: t('navigation.system'),
    items: [
      { to: '/telegram', label: t('navigation.telegramBot'), icon: Bot },
      { to: '/admins', label: t('navigation.administrators'), icon: KeyRound },
      { to: '/settings', label: t('navigation.settings'), icon: Settings },
    ]
  },
];

const Shell: React.FC = () => {
  const { user, loading, logout } = useAuth();
  const { t } = useI18n();
  const loc = useLocation();
  const nav = useNavigate();

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [donateOpen, setDonateOpen] = useState(false);
  const [notifs, setNotifs] = useState<any[]>([]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        setPaletteOpen((v) => !v);
      }

      if (e.key === 'Escape') {
        setDonateOpen(false);
        setNotifOpen(false);
      }
    };

    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (!user) return;

    dashboardApi.notifications()
      .then((r) => setNotifs(r.data || []))
      .catch(() => {});

    const t = setInterval(() => {
      dashboardApi.notifications()
        .then((r) => setNotifs(r.data || []))
        .catch(() => {});
    }, 30000);

    return () => clearInterval(t);
  }, [user]);

  if (loading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="animate-pulse text-aqua-primary">
          <Droplet className="h-10 w-10" />
        </div>
      </div>
    );
  }

  if (!user) return <LoginPage />;

  const unread = notifs.filter((n) => !n.read).length;

  return (
    <div className="flex h-screen overflow-hidden">
      <aside className={clsx(
        'fixed inset-y-0 left-0 z-40 flex w-[276px] transform flex-col border-r border-aqua-border/70 bg-[#09131c]/95 shadow-[18px_0_60px_-24px_rgba(0,229,212,0.22)] backdrop-blur-2xl transition-[transform,box-shadow] duration-300 lg:static lg:translate-x-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full'
      )}>
        <div className="flex h-16 shrink-0 items-center gap-2.5 border-b border-aqua-border/60 px-5">
          <div className="relative flex h-9 w-9 items-center justify-center overflow-hidden rounded-xl bg-aqua-gradient shadow-aqua">
            <Droplet className="relative z-10 h-5 w-5 text-aqua-bg" />
            <div className="absolute inset-0 bg-white/20 opacity-0 transition-opacity hover:opacity-100" />
          </div>

          <div>
            <div className="text-sm font-bold gradient-text">AquaPanel</div>
            <div className="text-[10px] uppercase tracking-wider text-aqua-muted">{t('common.xrayControl')}</div>
          </div>

          <button className="ml-auto text-aqua-muted lg:hidden" onClick={() => setSidebarOpen(false)}>
            <X className="h-5 w-5" />
          </button>
        </div>

        <nav className="sidebar-nav flex-1 space-y-6 overflow-y-auto px-3 py-5">
          {NAV(t).map((group) => (
            <div key={group.section}>
              <div className="nav-group-label px-3 pb-2 text-[10px] font-bold uppercase tracking-[0.18em] text-aqua-muted/65">
                {group.section}
              </div>

              <div className="space-y-1">
                {group.items.map((it) => {
                  const active = it.to === '/' ? loc.pathname === '/' : loc.pathname === it.to || loc.pathname.startsWith(`${it.to}/`);
                  const Icon = it.icon;

                  return (
                    <button
                      key={it.to}
                      onClick={() => {
                        nav(it.to);
                        setSidebarOpen(false);
                      }}
                      className={clsx('nav-item group/nav w-full', active && 'nav-item-active')}
                    >
                      <Icon className="h-4 w-4" />
                      <span>{it.label}</span>
                      {active && <ChevronRight className="ml-auto h-3.5 w-3.5" />}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </nav>

        <div className="shrink-0 space-y-2 border-t border-aqua-border/60 p-3">
          <button
            onClick={() => setDonateOpen(true)}
            className="group flex w-full min-w-0 items-center gap-3 rounded-xl border border-pink-400/20 bg-gradient-to-r from-pink-500/10 to-aqua-primary/10 p-3 text-start transition hover:border-pink-400/50 hover:from-pink-500/20 hover:to-aqua-primary/20"
          >
            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-pink-500/15 text-pink-400 transition group-hover:scale-110">
              <Heart className="h-4 w-4" />
            </div>

            <div className="min-w-0 flex-1 text-start">
              <div className="break-words text-sm font-semibold leading-5 text-aqua-text">{t('common.donate')}</div>
              <div className="break-words text-[10px] leading-4 text-aqua-muted">{t('common.supportDevelopment')}</div>
            </div>

            <ChevronRight className="h-4 w-4 shrink-0 text-aqua-muted transition group-hover:translate-x-1 group-hover:text-pink-400 rtl:rotate-180 rtl:group-hover:-translate-x-1" />
          </button>

          <div className="flex items-center gap-3 rounded-xl bg-aqua-elevated/60 p-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-aqua-primary/15 text-sm font-semibold text-aqua-primary">
              {user.username?.[0]?.toUpperCase() || 'A'}
            </div>

            <div className="min-w-0 flex-1">
              <div className="truncate text-sm font-medium text-aqua-text">{user.username}</div>
              <div className="text-[11px] capitalize text-aqua-muted">{user.role}</div>
            </div>

            <button onClick={logout} className="text-aqua-muted hover:text-red-300" title={t('common.signOut')}>
              <LogOut className="h-4 w-4" />
            </button>
          </div>
        </div>
      </aside>

      {sidebarOpen && (
        <div
          className="fixed inset-0 z-30 bg-black/50 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      <div className="flex flex-1 flex-col overflow-hidden">
        <header className="flex h-16 items-center gap-3 border-b border-aqua-border/60 bg-aqua-surface/40 px-4 backdrop-blur-xl lg:px-6">
          <button className="text-aqua-muted lg:hidden" onClick={() => setSidebarOpen(true)}>
            <Menu className="h-5 w-5" />
          </button>

          <button
            onClick={() => setPaletteOpen(true)}
            className="group flex w-full max-w-md items-center gap-2 rounded-xl border border-aqua-border bg-aqua-bg/60 px-3 py-2 text-sm text-aqua-muted transition hover:border-aqua-primary/40 hover:text-aqua-text"
          >
            <Search className="h-4 w-4" />
            <span>{t('common.searchJump')}</span>

            <span className="ml-auto flex items-center gap-1 rounded-md border border-aqua-border px-1.5 py-0.5 text-[10px]">
              <Command className="h-3 w-3" />K
            </span>
          </button>

          <div className="ml-auto flex items-center gap-1.5">
            <div className="relative">
              <button
                onClick={() => setNotifOpen((v) => !v)}
                className="relative rounded-xl p-2.5 text-aqua-muted hover:bg-aqua-elevated hover:text-aqua-text"
              >
                <Bell className="h-4.5 w-4.5" />
                {unread > 0 && (
                  <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-aqua-primary shadow-aqua" />
                )}
              </button>

              {notifOpen && (
                <div className="card-elevated absolute right-0 z-50 mt-2 w-80 p-2">
                  <div className="px-3 py-2 text-xs font-semibold uppercase tracking-wider text-aqua-muted">
                    {t('common.notifications')}
                  </div>

                  <div className="max-h-80 overflow-y-auto">
                    {notifs.length === 0 && (
                      <div className="px-3 py-6 text-center text-sm text-aqua-muted">
                        {t('common.noNotifications')}
                      </div>
                    )}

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
            <LanguageSelector />
          </div>
        </header>

        <main className="flex-1 overflow-y-auto p-4 lg:p-6">
          <Routes>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/xray" element={<XrayPage />} />
            <Route path="/inbounds" element={<InboundsPage />} />
            <Route path="/outbounds" element={<OutboundsPage />} />
            <Route path="/routing" element={<RoutingPage />} />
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

      {donateOpen && <DonationModal onClose={() => setDonateOpen(false)} />}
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