import React, { useEffect, useState } from 'react';
import { getToken, setToken } from '../api/client';
import { authApi } from '../api/client';

interface AuthState {
  user: any | null;
  loading: boolean;
  login: (u: string, p: string, t?: string) => Promise<boolean>;
  logout: () => void;
  refresh: () => Promise<void>;
}

export const AuthContext = React.createContext<AuthState>(null as any);
export const useAuth = () => React.useContext(AuthContext);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<any | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = async () => {
    if (!getToken()) {
      setUser(null);
      setLoading(false);
      return;
    }
    try {
      const r = await authApi.me();
      setUser(r.data);
    } catch {
      setToken(null);
      setUser(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { refresh(); }, []);

  const login = async (u: string, p: string, t?: string) => {
    const r = await authApi.login(u, p, t);
    if (r?.data?.token) {
      setToken(r.data.token);
      setUser(r.data.admin);
      return true;
    }
    return false;
  };

  const logout = async () => {
    try { await authApi.logout(); } catch {}
    setToken(null);
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ user, loading, login, logout, refresh }}>
      {children}
    </AuthContext.Provider>
  );
};
