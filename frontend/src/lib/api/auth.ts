import { postJson } from './client';
import { session } from '$lib/stores/session';

type AnyRes = Record<string, any>;

function parseJwt(token: string): any {
  try {
    const b = token.split('.')[1]?.replace(/-/g, '+').replace(/_/g, '/');
    if (!b) return {};
    const pad = b.padEnd(Math.ceil(b.length / 4) * 4, '=');
    return JSON.parse(atob(pad));
  } catch { return {}; }
}

function normRole(raw: string) {
  const r = (raw || '').toLowerCase();
  if (r === 'adm' || r === 'admin') return 'admin';
  if (r === 'tch' || r === 'teacher') return 'teacher';
  if (r === 'sdn' || r === 'student') return 'student';
  return r;
}

export async function login(email: string, password: string) {
  const res = await postJson<any>('/api/login', { email, password });
  const token = (res as AnyRes).token || (res as AnyRes).data?.token;
  if (!token) throw new Error('Token tidak ditemukan');
  session.set({ token });
  const claims = parseJwt(token);
  return normRole(claims.code_role || claims.role_code || '');
}

export async function register(payload: Record<string, unknown>) {
  return postJson('/api/register', payload);
}

export async function logout() {
  try { await postJson('/api/logout', {}); } catch {}
  session.clear();
}
