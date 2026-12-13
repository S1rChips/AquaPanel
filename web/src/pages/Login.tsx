import React, { useState } from 'react';
import { motion } from 'framer-motion';
import { Droplet, Lock, User, ShieldCheck, ArrowRight } from 'lucide-react';
import { useAuth } from '../hooks/useAuth';
import { useToast } from '../components/Toast';

export default function LoginPage() {
  const { login } = useAuth();
  const toast = useToast();
  const [username, setUsername] = useState('admin');
  const [password, setPassword] = useState('');
  const [totp, setTotp] = useState('');
  const [loading, setLoading] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      const ok = await login(username, password, totp || undefined);
      if (!ok) toast('error', 'Login failed');
    } catch (err: any) {
      if (err?.status === 202) {
        toast('info', 'Two-factor authentication required');
        return;
      }
      toast('error', err?.message || 'Login failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden p-6">
      {/* animated aurora background */}
      <div className="pointer-events-none absolute inset-0 -z-10">
        <div className="absolute -top-40 -left-40 h-96 w-96 rounded-full bg-aqua-primary/20 blur-3xl animated-gradient" />
        <div className="absolute top-1/3 -right-40 h-96 w-96 rounded-full bg-aqua-secondary/20 blur-3xl animated-gradient" />
        <div className="absolute bottom-0 left-1/3 h-72 w-72 rounded-full bg-aqua-accent/10 blur-3xl animated-gradient" />
      </div>
      <div className="w-full max-w-md">
        <motion.div initial={{ opacity: 0, y: 20 }} animate={{ opacity: 1, y: 0 }}
          className="glass-strong rounded-3xl p-8 glow-pulse">
          <div className="mb-6 flex flex-col items-center text-center">
            <div className="mb-3 flex h-16 w-16 items-center justify-center rounded-2xl bg-aqua-gradient shadow-aqua float-slow">
              <Droplet className="w-8 h-8 text-aqua-bg" />
            </div>
            <h1 className="text-3xl font-bold gradient-text">AquaPanel</h1>
            <p className="mt-1 text-sm text-aqua-muted">Next-generation Xray management platform</p>
          </div>

          <form onSubmit={submit} className="space-y-4">
            <div>
              <label className="label">Username</label>
              <div className="relative">
                <User className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
                <input className="input pl-10" value={username} onChange={(e) => setUsername(e.target.value)}
                  placeholder="admin" autoComplete="username" />
              </div>
            </div>
            <div>
              <label className="label">Password</label>
              <div className="relative">
                <Lock className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
                <input className="input pl-10" type="password" value={password}
                  onChange={(e) => setPassword(e.target.value)} placeholder="••••••••"
                  autoComplete="current-password" />
              </div>
            </div>
            <div>
              <label className="label">Two-factor code (optional)</label>
              <div className="relative">
                <ShieldCheck className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-aqua-muted" />
                <input className="input pl-10" value={totp} onChange={(e) => setTotp(e.target.value)}
                  placeholder="123456" inputMode="numeric" maxLength={6} />
              </div>
            </div>
            <button type="submit" disabled={loading} className="btn-primary w-full">
              {loading ? 'Signing in…' : 'Sign in'}
              {!loading && <ArrowRight className="w-4 h-4" />}
            </button>
          </form>

          <div className="mt-6 rounded-xl border border-aqua-border/60 bg-aqua-bg/40 p-3 text-xs text-aqua-muted">
            <span className="text-aqua-text font-medium">Default credentials:</span> admin / admin — change immediately after first login.
          </div>
        </motion.div>
        <div className="mt-4 text-center text-xs text-aqua-muted">
          AquaPanel · Turquoise Xray control plane
        </div>
      </div>
    </div>
  );
}
