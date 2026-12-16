import React from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { X } from 'lucide-react';
import clsx from 'clsx';

export const Modal: React.FC<{
  open: boolean;
  onClose: () => void;
  title?: React.ReactNode;
  children: React.ReactNode;
  size?: 'sm' | 'md' | 'lg' | 'xl';
  footer?: React.ReactNode;
}> = ({ open, onClose, title, children, size = 'md', footer }) => {
  const w = { sm: 'max-w-md', md: 'max-w-lg', lg: 'max-w-2xl', xl: 'max-w-4xl' }[size];
  return (
    <AnimatePresence>
      {open && (
        <motion.div
          className="fixed inset-0 z-50 flex items-center justify-center overflow-y-auto p-3 sm:p-5"
          initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}
        >
          <div className="absolute inset-0 bg-black/70 backdrop-blur-md" onClick={onClose} />
          <motion.div
            initial={{ opacity: 0, scale: 0.97, y: 12 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.97, y: 12 }}
            transition={{ type: 'spring', stiffness: 320, damping: 30 }}
            className={clsx('card-elevated relative flex max-h-[calc(100dvh-1.5rem)] w-full min-h-0 flex-col overflow-hidden p-0 shadow-2xl sm:max-h-[calc(100dvh-2.5rem)]', w)}
          >
            {title && (
              <div className="flex shrink-0 items-center justify-between border-b border-aqua-border/70 px-5 py-4 sm:px-6">
                <h2 className="min-w-0 truncate text-lg font-semibold text-aqua-text">{title}</h2>
                <button onClick={onClose} aria-label="Close dialog" className="ml-3 shrink-0 rounded-lg p-2 text-aqua-muted transition hover:bg-aqua-elevated hover:text-aqua-text">
                  <X className="w-5 h-5" />
                </button>
              </div>
            )}
            <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-5 sm:px-6">{children}</div>
            {footer && <div className="flex shrink-0 flex-wrap justify-end gap-2 border-t border-aqua-border/70 px-5 py-4 sm:px-6">{footer}</div>}
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
};

export const ConfirmDialog: React.FC<{
  open: boolean;
  title: string;
  message: React.ReactNode;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}> = ({ open, title, message, confirmText = 'Confirm', cancelText = 'Cancel', danger, onConfirm, onCancel }) => (
  <Modal open={open} onClose={onCancel} title={title} size="sm"
    footer={
      <>
        <button className="btn-secondary" onClick={onCancel}>{cancelText}</button>
        <button className={danger ? 'btn-danger' : 'btn-primary'} onClick={onConfirm}>{confirmText}</button>
      </>
    }
  >
    <div className="text-sm text-aqua-muted">{message}</div>
  </Modal>
);

export const Spinner: React.FC<{ className?: string }> = ({ className }) => (
  <svg className={clsx('animate-spin', className)} viewBox="0 0 24 24" fill="none">
    <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" opacity="0.2" />
    <path d="M12 2a10 10 0 0 1 10 10" stroke="currentColor" strokeWidth="3" strokeLinecap="round" />
  </svg>
);

export const EmptyState: React.FC<{ icon?: React.ReactNode; title: string; description?: string; action?: React.ReactNode }> = ({ icon, title, description, action }) => (
  <div className="flex flex-col items-center justify-center gap-3 py-12 text-center">
    <div className="rounded-2xl bg-aqua-elevated/60 p-4 text-aqua-primary">{icon}</div>
    <div>
      <div className="text-base font-medium text-aqua-text">{title}</div>
      {description && <div className="mt-1 text-sm text-aqua-muted">{description}</div>}
    </div>
    {action}
  </div>
);

export const StatCard: React.FC<{
  label: string; value: React.ReactNode; icon: React.ReactNode; trend?: string; accent?: 'primary' | 'green' | 'amber' | 'red';
}> = ({ label, value, icon, trend, accent = 'primary' }) => {
  const colors = {
    primary: 'from-aqua-primary/25 to-transparent text-aqua-primary',
    green: 'from-emerald-500/25 to-transparent text-emerald-400',
    amber: 'from-amber-500/25 to-transparent text-amber-400',
    red: 'from-red-500/25 to-transparent text-red-400',
  }[accent];
  const ring = {
    primary: 'group-hover:border-aqua-primary/40',
    green: 'group-hover:border-emerald-500/40',
    amber: 'group-hover:border-amber-500/40',
    red: 'group-hover:border-red-500/40',
  }[accent];
  return (
    <div className={`card p-5 relative overflow-hidden hover-lift group ${ring}`}>
      <div className={`absolute -right-10 -top-10 h-28 w-28 rounded-full bg-gradient-to-br ${colors} blur-2xl opacity-70`} />
      <div className="relative flex items-start justify-between">
        <div>
          <div className="text-[11px] font-semibold uppercase tracking-wider text-aqua-muted">{label}</div>
          <div className="mt-2 text-2xl font-bold text-aqua-text tabular-nums">{value}</div>
          {trend && <div className="mt-1 text-xs text-aqua-muted">{trend}</div>}
        </div>
        <div className={`rounded-xl bg-aqua-elevated/80 p-2.5 ${colors.split(' ').pop()}`}>{icon}</div>
      </div>
    </div>
  );
};

export const Badge: React.FC<{ variant?: 'aqua' | 'green' | 'red' | 'muted' | 'amber'; children: React.ReactNode }> = ({ variant = 'muted', children }) => {
  const cls = { aqua: 'badge-aqua', green: 'badge-green', red: 'badge-red', muted: 'badge-muted', amber: 'badge-amber' }[variant];
  return <span className={cls}>{children}</span>;
};

export const Toggle: React.FC<{ checked: boolean; onChange: (v: boolean) => void; disabled?: boolean }> = ({ checked, onChange, disabled }) => (
  <button
    type="button"
    disabled={disabled}
    onClick={() => onChange(!checked)}
    className={clsx('relative h-6 w-11 rounded-full transition-colors disabled:opacity-50',
      checked ? 'bg-aqua-gradient' : 'bg-aqua-elevated border border-aqua-border')}
  >
    <span className={clsx('absolute top-0.5 left-0.5 h-5 w-5 rounded-full bg-white shadow transition-transform',
      checked && 'translate-x-5')} />
  </button>
);

export const Field: React.FC<{ label: string; children: React.ReactNode; hint?: string }> = ({ label, children, hint }) => (
  <div>
    <label className="label">{label}</label>
    {children}
    {hint && <div className="mt-1 text-xs text-aqua-muted">{hint}</div>}
  </div>
);

export const Tabs: React.FC<{ value: string; onChange: (v: string) => void; children: React.ReactNode }> = ({ value, onChange, children }) => (
  <div className="space-y-4">
    <div className="flex gap-2 border-b border-aqua-border" role="tablist">
      {React.Children.map(children, (child) => {
        if (React.isValidElement(child) && child.type === TabList) {
          return React.cloneElement(child, { value, onChange });
        }
        return child;
      })}
    </div>
    {React.Children.map(children, (child) => {
      if (React.isValidElement(child) && child.type === TabPanel) {
        return child.props.value === value ? child : null;
      }
      return child;
    })}
  </div>
);

export const TabList: React.FC<{ value: string; onChange: (v: string) => void; children: React.ReactNode; className?: string }> = ({ value, onChange, children, className }) => (
  <div className={clsx('flex gap-1', className)} role="tablist">
    {React.Children.map(children, (child) => {
      if (React.isValidElement(child) && child.type === Tab) {
        const isActive = child.props.value === value;
        return React.cloneElement(child, { isActive, onClick: () => onChange(child.props.value) });
      }
      return child;
    })}
  </div>
);

export const Tab: React.FC<{ value: string; children: React.ReactNode; isActive?: boolean; onClick?: () => void; className?: string }> = ({ value, children, isActive, onClick, className }) => (
  <button
    type="button"
    role="tab"
    aria-selected={isActive}
    onClick={onClick}
    className={clsx(
      'px-4 py-2 text-sm font-medium rounded-t-xl transition-colors',
      className,
      isActive ? 'bg-aqua-primary text-aqua-bg' : 'text-aqua-muted hover:text-aqua-text hover:bg-aqua-elevated'
    )}
  >
    {children}
  </button>
);

export const TabPanel: React.FC<{ value: string; children: React.ReactNode; className?: string }> = ({ value, children, className }) => (
  <div role="tabpanel" id={`panel-${value}`} className={className}>
    {children}
  </div>
);

export const Select: React.FC<{
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
  className?: string;
  disabled?: boolean;
}> = ({ value, onChange, options, className, disabled }) => (
  <select
    value={value}
    onChange={(e) => onChange(e.target.value)}
    disabled={disabled}
    className={clsx('input', className)}
  >
    {options.map((opt) => (
      <option key={opt.value} value={opt.value}>{opt.label}</option>
    ))}
  </select>
);
