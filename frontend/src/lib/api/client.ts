import { browser } from '$app/environment';
import { get } from 'svelte/store';
import { session } from '$lib/stores/session';
import type { ApiMessage } from '$lib/types/api';

export const API_BASE = import.meta.env.PUBLIC_API_BASE_URL ?? 'http://localhost:8000';

export class ApiError extends Error {
  status: number;
  data: any;
  constructor(status: number, data: any) {
    super(data?.message || data?.errors || 'Request failed');
    this.status = status;
    this.data = data;
  }
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<ApiMessage<T>> {
  const s = get(session);
  const headers = new Headers(init.headers ?? {});
  if (!headers.has('Content-Type') && !(init.body instanceof FormData)) headers.set('Content-Type', 'application/json');
  if (s?.token) headers.set('Authorization', 'Bearer ' + s.token);

  const res = await fetch(API_BASE + path, { ...init, headers });
  const newToken = res.headers.get('X-New-Token');
  if (newToken && browser) session.patch({ token: newToken });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (res.status === 401 && browser) session.clear();
    throw new ApiError(res.status, data);
  }
  return data as ApiMessage<T>;
}

export const getJson = <T>(path: string) => api<T>(path);
export const postJson = <T>(path: string, body: unknown) => api<T>(path, { method: 'POST', body: JSON.stringify(body) });
export const putJson = <T>(path: string, body: unknown) => api<T>(path, { method: 'PUT', body: JSON.stringify(body) });
export const delJson = <T>(path: string) => api<T>(path, { method: 'DELETE' });
