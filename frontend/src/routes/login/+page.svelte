<script lang="ts">
  import { login } from '$lib/api/auth';
  import { goto } from '$app/navigation';

  let email = $state('');
  let password = $state('');
  let error = $state('');
  let loading = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    error = ''; loading = true;
    try {
      const role = await login(email, password);
      const r = role === 'adm' ? 'admin' : role === 'tch' ? 'teacher' : role === 'sdn' ? 'student' : role;
      goto(r === 'admin' ? '/admin' : r === 'teacher' ? '/teacher/exams' : '/me/exams');
    } catch (err: any) {
      error = err?.data?.errors || err?.data?.message || err?.message || 'Login gagal';
    } finally { loading = false; }
  }
</script>

<div class="card pad auth-card">
  <div class="stack" style="gap:1rem">
    <div>
      <p class="eyebrow">Selamat datang</p>
      <h1>Masuk ke Scorely</h1>
      <p class="muted">Kelola ujian dan nilai dengan alur yang jelas.</p>
    </div>
    {#if error}<div class="alert error">{error}</div>{/if}
    <form class="stack" onsubmit={submit}>
      <div class="field">
        <label for="email">Email</label>
        <input id="email" type="email" bind:value={email} placeholder="nama@sekolah.id" required />
      </div>
      <div class="field">
        <label for="password">Password</label>
        <input id="password" type="password" bind:value={password} placeholder="Password" required />
      </div>
      <button class="btn primary" disabled={loading} type="submit">{loading ? 'Memproses...' : 'Masuk'}</button>
    </form>
    <p class="muted">Belum punya akun? <a class="link" href="/register">Daftar siswa</a></p>
  </div>
</div>

<style>
  .auth-card{padding:1.5rem}
  .eyebrow{margin:0 0 .35rem;color:var(--accent);font-weight:700;font-size:.85rem;text-transform:uppercase;letter-spacing:.06em}
  h1{margin:0;font-size:1.8rem;letter-spacing:-.02em}
  p{margin:.25rem 0 0}
  .link{color:var(--accent);font-weight:700}
</style>
