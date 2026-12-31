export interface ApiEnvelope<T> {
  ok: boolean;
  data?: T;
  code?: string;
  message?: string;
}

const TOKEN_KEY = 'venus_admin_v2_token';

export function getToken(): string | null {
  try {
    return localStorage.getItem(TOKEN_KEY);
  } catch {
    return null;
  }
}

export function setToken(token: string | null) {
  try {
    if (token) localStorage.setItem(TOKEN_KEY, token);
    else localStorage.removeItem(TOKEN_KEY);
  } catch {
    // ignore storage errors
  }
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...((options.headers as Record<string, string>) || {}),
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const resp = await fetch(path, { ...options, headers });
  const env = (await resp.json().catch(() => ({}))) as ApiEnvelope<T>;
  if (!resp.ok || !env.ok) {
    throw new Error(env.message || `خطأ في الاتصال (${resp.status})`);
  }
  return env.data as T;
}

const numFmt = new Intl.NumberFormat('en-US');

export function formatIQD(value: number): string {
  const n = Math.round(Number(value) || 0);
  return `\u200E${n < 0 ? '-' : ''}${numFmt.format(Math.abs(n))}\u200E د.ع`;
}

export function formatNum(value: number): string {
  return numFmt.format(Math.round(Number(value) || 0));
}

export function formatDate(raw?: string | null): string {
  if (!raw) return '—';
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return '—';
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `\u200E${y}/${m}/${day}\u200E`;
}
