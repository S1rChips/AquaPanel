import React, { useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { AnimatePresence, motion } from 'framer-motion';
import { Search, CornerDownLeft } from 'lucide-react';
import clsx from 'clsx';

const PAGES = [
  { to: '/', label: 'Dashboard', group: 'Overview' },
  { to: '/xray', label: 'Xray Engine', group: 'Overview' },
  { to: '/inbounds', label: 'Inbounds', group: 'Proxy' },
  { to: '/outbounds', label: 'Outbounds', group: 'Proxy' },
  { to: '/routing', label: 'Routing Rules', group: 'Proxy' },
  { to: '/clients', label: 'Clients', group: 'Proxy' },
  { to: '/subscriptions', label: 'Subscriptions', group: 'Proxy' },
  { to: '/packages', label: 'Packages', group: 'Commerce' },
  { to: '/orders', label: 'Orders', group: 'Commerce' },
  { to: '/nodes', label: 'Nodes', group: 'Infrastructure' },
  { to: '/certificates', label: 'SSL / Domains', group: 'Infrastructure' },
  { to: '/backups', label: 'Backups', group: 'Infrastructure' },
  { to: '/logs', label: 'Logs', group: 'Infrastructure' },
  { to: '/telegram', label: 'Telegram Bot', group: 'System' },
  { to: '/admins', label: 'Administrators', group: 'System' },
  { to: '/settings', label: 'Settings', group: 'System' },
];

export default function CommandPalette({ open, onClose }: { open: boolean; onClose: () => void }) {
  const nav = useNavigate();
  const [q, setQ] = useState('');
  const [sel, setSel] = useState(0);
  const results = useMemo(() => PAGES.filter((p) => p.label.toLowerCase().includes(q.toLowerCase())), [q]);

  useEffect(() => { setSel(0); }, [q]);
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
      if (e.key === 'ArrowDown') setSel((s) => Math.min(s + 1, results.length - 1));
      if (e.key === 'ArrowUp') setSel((s) => Math.max(s - 1, 0));
      if (e.key === 'Enter' && results[sel]) {
        nav(results[sel].to);
        onClose();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, results, sel, nav, onClose]);

  return (
    <AnimatePresence>
      {open && (
        <motion.div className="fixed inset-0 z-50 flex items-start justify-center p-4 pt-32"
          initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
          <div className="absolute inset-0 bg-black/60 backdrop-blur-sm" onClick={onClose} />
          <motion.div
            initial={{ opacity: 0, y: -10, scale: 0.98 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -10, scale: 0.98 }}
            className="card-elevated relative w-full max-w-xl overflow-hidden p-0"
          >
            <div className="flex items-center gap-3 border-b border-aqua-border px-4 py-3">
              <Search className="w-4.5 h-4.5 text-aqua-muted" />
              <input
                autoFocus
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Type a command or search…"
                className="flex-1 bg-transparent text-sm text-aqua-text placeholder:text-aqua-muted outline-none"
              />
              <kbd className="rounded border border-aqua-border px-1.5 py-0.5 text-[10px] text-aqua-muted">ESC</kbd>
            </div>
            <div className="max-h-80 overflow-y-auto p-2">
              {results.length === 0 && (
                <div className="px-3 py-6 text-center text-sm text-aqua-muted">No results</div>
              )}
              {results.map((r, i) => (
                <button key={r.to}
                  onMouseEnter={() => setSel(i)}
                  onClick={() => { nav(r.to); onClose(); }}
                  className={clsx('flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm',
                    i === sel ? 'bg-aqua-primary/10 text-aqua-text' : 'text-aqua-muted')}>
                  <span className="text-aqua-muted">{r.group}</span>
                  <span className="flex-1">{r.label}</span>
                  {i === sel && <CornerDownLeft className="w-3.5 h-3.5 text-aqua-primary" />}
                </button>
              ))}
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
