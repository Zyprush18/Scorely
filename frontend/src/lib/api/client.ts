export const API_BASE = import.meta.env.PUBLIC_API_BASE_URL ?? 'http://localhost:8000';

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init.headers ?? {})
    }
  });
  const data = await res.json().catch(() => null);
  if (!res.ok) throw data ?? { message: 'Request failed' };
  return data as T;
}
