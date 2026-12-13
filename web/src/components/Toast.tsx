import React, { createContext, useCallback, useContext, useState } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { CheckCircle2, XCircle, Info, AlertTriangle, X } from 'lucide-react';

type ToastType = 'success' | 'error' | 'info' | 'warning';
interface Toast { id: number; type: ToastType; message: string; }

const ToastCtx = createContext<(type: ToastType, message: string) => void>(() => {});
export const useToast = () => useContext(ToastCtx);

export const ToastProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const push = useCallback((type: ToastType, message: string) => {
    const id = Date.now() + Math.random();
    setToasts((t) => [...t, { id, type, message }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 4000);
  }, []);
  const remove = (id: number) => setToasts((t) => t.filter((x) => x.id !== id));

  const icon = (t: ToastType) => {
    const cls = 'w-5 h-5';
    switch (t) {
      case 'success': return <CheckCircle2 className={cls + ' text-emerald-400'} />;
      case 'error': return <XCircle className={cls + ' text-red-400'} />;
      case 'warning': return <AlertTriangle className={cls + ' text-amber-400'} />;
      default: return <Info className={cls + ' text-aqua-primary'} />;
    }
  };

  return (
    <ToastCtx.Provider value={push}>
      {children}
      <div className="fixed bottom-6 right-6 z-[9999] flex flex-col gap-2 max-w-sm">
        <AnimatePresence>
          {toasts.map((t) => (
            <motion.div
              key={t.id}
              initial={{ opacity: 0, x: 40, scale: 0.95 }}
              animate={{ opacity: 1, x: 0, scale: 1 }}
              exit={{ opacity: 0, x: 40, scale: 0.95 }}
              className="card-elevated flex items-start gap-3 px-4 py-3"
            >
              {icon(t.type)}
              <div className="flex-1 text-sm text-aqua-text">{t.message}</div>
              <button onClick={() => remove(t.id)} className="text-aqua-muted hover:text-aqua-text">
                <X className="w-4 h-4" />
              </button>
            </motion.div>
          ))}
        </AnimatePresence>
      </div>
    </ToastCtx.Provider>
  );
};
