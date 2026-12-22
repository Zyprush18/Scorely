import { writable, derived } from 'svelte/store';
import { browser } from '$app/environment';

export type Session = { token: string } | null;

const key = 'scorely_session';

function parseJwt(token: string): any {
  try {
    const b = token.split('.')[1]?.replace(/-/g, '+').replace(/_/g, '/');
    if (!b) return {};
    const pad = b.padEnd(Math.ceil(b.length / 4) * 4, '=');
    return JSON.parse(atob(pad));
  } catch {
    return {};
  }
}

function load(): Session {
  if (!browser) return null;
  try {
    const raw = JSON.parse(localStorage.getItem(key) || 'null');
    if (!raw) return null;
    // migrate old shape {token,role,...}
    const token = typeof raw === 'string' ? raw : raw.token;
    return token ? { token } : null;
  } catch {
    return null;
  }
}

function createSession() {
  const { subscribe, set, update } = writable<Session>(load());
  return {
    subscribe,
    set(value: Session) {
      if (browser) {
        if (value?.token) localStorage.setItem(key, JSON.stringify({ token: value.token }));
        else localStorage.removeItem(key);
      }
      set(value?.token ? { token: value.token } : null);
    },
    setToken(token: string) {
      this.set({ token });
    },
    patch(value: Partial<{ token: string }>) {
      update((cur) => {
        const token = value.token ?? cur?.token ?? '';
        const next = token ? { token } : null;
        if (browser) {
          if (next) localStorage.setItem(key, JSON.stringify(next));
          else localStorage.removeItem(key);
        }
        return next;
      });
    },
    clear() {
      if (browser) localStorage.removeItem(key);
      set(null);
    }
  };
}

export const session = createSession();

function normRole(raw: string) {
  const r = (raw || '').toLowerCase();
  if (r === 'adm' || r === 'admin') return 'admin';
  if (r === 'tch' || r === 'teacher') return 'teacher';
  if (r === 'sdn' || r === 'student') return 'student';
  return r;
}

export const claims = derived(session, ($s) => {
  const c = $s?.token ? parseJwt($s.token) : {};
  const raw = c.code_role || c.role_code || '';
  return { role: normRole(raw), userId: Number(c.sub || c.id_user || 0), rawRole: raw };
});
