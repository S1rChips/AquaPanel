// AquaPanel API client
const TOKEN_KEY = 'aqua_token';

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}
export function setToken(t: string | null) {
  if (t) localStorage.setItem(TOKEN_KEY, t);
  else localStorage.removeItem(TOKEN_KEY);
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T = any>(path: string, opts: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(opts.headers as Record<string, string>),
  };
  const token = getToken();
  if (token) headers['Authorization'] = `Bearer ${token}`;
  const res = await fetch(`/api${path}`, { ...opts, headers, credentials: 'include' });
  const ct = res.headers.get('content-type') || '';
  let body: any = null;
  if (ct.includes('application/json')) {
    body = await res.json();
  } else if (ct.includes('text/') || ct.includes('yaml')) {
    body = await res.text();
  } else if (ct.includes('image/')) {
    body = await res.blob();
  } else {
    try { body = await res.json(); } catch { body = await res.text(); }
  }
  if (!res.ok) {
    const msg = (body && body.error) || res.statusText || 'request failed';
    if (res.status === 401) {
      setToken(null);
    }
    throw new ApiError(res.status, msg);
  }
  return body as T;
}

export const api = {
  get: <T = any>(p: string) => request<T>(p),
  post: <T = any>(p: string, body?: any) => request<T>(p, { method: 'POST', body: body ? JSON.stringify(body) : undefined }),
  put: <T = any>(p: string, body?: any) => request<T>(p, { method: 'PUT', body: body ? JSON.stringify(body) : undefined }),
  del: <T = any>(p: string) => request<T>(p, { method: 'DELETE' }),
  upload: <T = any>(p: string, fd: FormData) =>
    request<T>(p, { method: 'POST', body: fd, headers: {} as any }),
  raw: (p: string) => fetch(`/api${p}`, { headers: { Authorization: `Bearer ${getToken() || ''}` } }),
};

// ====== Auth ======
export const authApi = {
  login: (username: string, password: string, totp?: string) =>
    api.post<any>('/login', { username, password, totp }),
  logout: () => api.post('/logout'),
  me: () => api.get<any>('/me'),
  changePassword: (old_password: string, new_password: string) =>
    api.post('/change-password', { old_password, new_password }),
  setup2FA: () => api.post<any>('/2fa/setup'),
  verify2FA: (code: string) => api.post('/2fa/verify', { code }),
  disable2FA: () => api.post('/2fa/disable'),
};

// ====== Dashboard ======
export const dashboardApi = {
  get: () => api.get<any>('/dashboard'),
  activities: (limit = 20) => api.get<any>(`/activities?limit=${limit}`),
  notifications: () => api.get<any>('/notifications'),
  readNotification: (id: number) => api.post(`/notifications/${id}/read`),
};

// ====== Xray ======
export const xrayApi = {
  status: () => api.get<any>('/xray/status'),
  start: () => api.post<any>('/xray/start'),
  stop: () => api.post<any>('/xray/stop'),
  restart: () => api.post<any>('/xray/restart'),
  validate: () => api.post<any>('/xray/validate'),
  regenerate: () => api.post<any>('/xray/regenerate'),
  install: () => api.post<any>('/xray/install'),
  logs: () => api.get<any>('/xray/logs'),
};

// ====== Inbounds ======
export const inboundApi = {
  list: (search?: string) => api.get<any[]>(`/inbounds${search ? `?search=${encodeURIComponent(search)}` : ''}`),
  get: (id: number) => api.get<any>(`/inbounds/${id}`),
  create: (body: any) => api.post<any>('/inbounds', body),
  update: (id: number, body: any) => api.put<any>(`/inbounds/${id}`, body),
  delete: (id: number) => api.del(`/inbounds/${id}`),
  toggle: (id: number) => api.post<any>(`/inbounds/${id}/toggle`),
  bulk: (ids: number[], op: string) => api.post('/inbounds/bulk', { ids, op }),
  import: (uri: string) => api.post<any>('/inbounds/import', { uri }),
  protocols: () => api.get<any>('/inbounds/protocols'),
  options: () => api.get<any>('/inbounds/options'),
  qrUrl: (id: number) => `/api/inbounds/${id}/qr`,
};

// ====== Outbounds ======
export const outboundApi = {
  list: () => api.get<any[]>('/outbounds'),
  get: (id: number) => api.get<any>(`/outbounds/${id}`),
  create: (body: any) => api.post<any>('/outbounds', body),
  update: (id: number, body: any) => api.put<any>(`/outbounds/${id}`, body),
  delete: (id: number) => api.del(`/outbounds/${id}`),
  toggle: (id: number) => api.post<any>(`/outbounds/${id}/toggle`),
  bulk: (ids: number[], op: string) => api.post('/outbounds/bulk', { ids, op }),
};

// ====== Routing Rules ======
export const routingApi = {
  list: () => api.get<any[]>('/routing-rules'),
  get: (id: number) => api.get<any>(`/routing-rules/${id}`),
  create: (body: any) => api.post<any>('/routing-rules', body),
  update: (id: number, body: any) => api.put<any>(`/routing-rules/${id}`, body),
  delete: (id: number) => api.del(`/routing-rules/${id}`),
  toggle: (id: number) => api.post<any>(`/routing-rules/${id}/toggle`),
  bulk: (ids: number[], op: string) => api.post('/routing-rules/bulk', { ids, op }),
  reorder: (ids: number[]) => api.post('/routing-rules/reorder', { ids }),
};

// ====== Clients ======
export const clientApi = {
  listByInbound: (id: number) => api.get<any[]>(`/inbounds/${id}/clients`),
  list: (params: Record<string, string> = {}) => {
    const q = new URLSearchParams(params).toString();
    return api.get<any[]>(`/clients${q ? `?${q}` : ''}`);
  },
  get: (id: number) => api.get<any>(`/clients/${id}`),
  create: (inboundId: number, body: any) => api.post<any>(`/inbounds/${inboundId}/clients`, body),
  update: (id: number, body: any) => api.put<any>(`/clients/${id}`, body),
  delete: (id: number) => api.del(`/clients/${id}`),
  toggle: (id: number) => api.post<any>(`/clients/${id}/toggle`),
  resetTraffic: (id: number) => api.post(`/clients/${id}/reset-traffic`),
  regenSub: (id: number) => api.post<any>(`/clients/${id}/regen-sub`),
  qrUrl: (id: number) => `/api/clients/${id}/qr`,
  link: (id: number) => api.get<any>(`/clients/${id}/link`),
  bulk: (ids: number[], op: string) => api.post('/clients/bulk', { ids, op }),
  ips: (id: number) => api.get<any>(`/clients/${id}/ips`),
  renew: (id: number, days: number) => api.post<any>(`/clients/${id}/renew`, { days }),
  preview: (id: number) => api.get<any>(`/clients/${id}/preview-sub`),
};

// ====== Subscriptions ======
export const subApi = {
  listTemplates: () => api.get<any>('/sub-templates'),
  createTemplate: (body: any) => api.post<any>('/sub-templates', body),
  updateTemplate: (id: number, body: any) => api.put<any>(`/sub-templates/${id}`, body),
  deleteTemplate: (id: number) => api.del(`/sub-templates/${id}`),
};

// ====== Settings ======
export const settingsApi = {
  list: () => api.get<any>('/settings'),
  update: (body: Record<string, string>) => api.put('/settings', body),
  get: (key: string) => api.get<any>(`/settings/${key}`),
  set: (key: string, value: string) => api.put(`/settings/${key}`, { value }),
};

// ====== Packages / Orders / Payments ======
export const shopApi = {
  packages: () => api.get<any>('/packages'),
  createPackage: (b: any) => api.post<any>('/packages', b),
  updatePackage: (id: number, b: any) => api.put<any>(`/packages/${id}`, b),
  deletePackage: (id: number) => api.del(`/packages/${id}`),
  orders: () => api.get<any>('/orders'),
  createOrder: (b: any) => api.post<any>('/orders', b),
  verifyOrder: (id: number) => api.put<any>(`/orders/${id}`),
  rejectOrder: (id: number) => api.post<any>(`/orders/${id}/reject`),
  payments: () => api.get<any>('/payments'),
  verifyPayment: (id: number) => api.post<any>(`/payments/${id}/verify`),
  discounts: () => api.get<any>('/discounts'),
  createDiscount: (b: any) => api.post<any>('/discounts', b),
  deleteDiscount: (id: number) => api.del(`/discounts/${id}`),
};

// ====== Nodes ======
export const nodeApi = {
  list: () => api.get<any>('/nodes'),
  create: (b: any) => api.post<any>('/nodes', b),
  update: (id: number, b: any) => api.put<any>(`/nodes/${id}`, b),
  delete: (id: number) => api.del(`/nodes/${id}`),
  health: (id: number) => api.get<any>(`/nodes/${id}/health`),
};

// ====== Certificates ======
export const certApi = {
  list: () => api.get<any>('/certificates'),
  issue: (b: any) => api.post<any>('/certificates', b),
  delete: (id: number) => api.del(`/certificates/${id}`),
};

// ====== Backups ======
export const backupApi = {
  list: () => api.get<any>('/backups'),
  create: () => api.post<any>('/backups'),
  downloadUrl: (id: number) => `/api/backups/${id}/download`,
  restore: (fd: FormData) => api.upload<any>('/backups/restore', fd),
};

// ====== Logs ======
export const logApi = {
  list: (params: Record<string, string> = {}) => {
    const q = new URLSearchParams(params).toString();
    return api.get<any>(`/logs${q ? `?${q}` : ''}`);
  },
};

// ====== Admins ======
export const adminApi = {
  list: () => api.get<any>('/admins'),
  create: (b: any) => api.post<any>('/admins', b),
  delete: (id: number) => api.del(`/admins/${id}`),
};

// ====== Telegram ======
export const telegramApi = {
  users: () => api.get<any>('/telegram/users'),
  settings: () => api.get<any>('/telegram/settings'),
  updateSettings: (b: Record<string, string>) => api.put('/telegram/settings', b),
};

// ====== Sessions / API Keys ======
export const accountApi = {
  sessions: () => api.get<any>('/sessions'),
  deleteSession: (id: number) => api.del(`/sessions/${id}`),
  apiKeys: () => api.get<any>('/api-keys'),
  createApiKey: (name: string) => api.post<any>('/api-keys', { name }),
  deleteApiKey: (id: number) => api.del(`/api-keys/${id}`),
};

// ====== System (update check / API docs) ======
export const systemApi = {
  updateCheck: () => api.get<any>('/update/check'),
  docs: () => api.get<any>('/docs'),
  docsUrl: '/api/docs',
};
