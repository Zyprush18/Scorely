<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { session } from '$lib/stores/session';
  import { get } from 'svelte/store';

  function roleFromToken(token: string) {
    try {
      const b = token.split('.')[1]?.replace(/-/g, '+').replace(/_/g, '/');
      if (!b) return '';
      const c = JSON.parse(atob(b.padEnd(Math.ceil(b.length / 4) * 4, '=')));
      const raw = (c.code_role || c.role_code || '').toLowerCase();
      if (raw === 'adm' || raw === 'admin') return 'admin';
      if (raw === 'tch' || raw === 'teacher') return 'teacher';
      if (raw === 'sdn' || raw === 'student') return 'student';
      return raw;
    } catch { return ''; }
  }

  onMount(() => {
    const s = get(session);
    if (!s?.token) { goto('/login'); return; }
    const role = roleFromToken(s.token);
    goto(role === 'admin' ? '/admin' : role === 'teacher' ? '/teacher/exams' : '/me/exams');
  });
</script>
<div class="page"><div class="card pad">Mengalihkan...</div></div>
