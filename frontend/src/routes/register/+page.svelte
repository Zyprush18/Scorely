<script lang="ts">
  import { register } from '$lib/api/auth';
  import { goto } from '$app/navigation';

  let form = $state({ email:'', password:'', name:'', nisn:'', gender:'L', address:'', phone:'', class_id:'' });
  let error = $state(''); let ok = $state(''); let loading = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault(); error=''; ok=''; loading=true;
    try {
      await register({ ...form, class_id: Number(form.class_id) });
      ok = 'Registrasi berhasil. Silakan login.';
      setTimeout(() => goto('/login'), 700);
    } catch (err: any) {
      error = err?.data?.errors || err?.data?.message || err?.message || 'Registrasi gagal';
    } finally { loading=false; }
  }
</script>

<div class="card pad auth-card">
  <div class="stack" style="gap:1rem">
    <div>
      <p class="eyebrow">Akun siswa</p>
      <h1>Daftar Scorely</h1>
      <p class="muted">Isi data diri untuk membuat akun siswa.</p>
    </div>
    {#if error}<div class="alert error">{error}</div>{/if}
    {#if ok}<div class="alert ok">{ok}</div>{/if}
    <form class="stack" onsubmit={submit}>
      <div class="field"><label for="name">Nama</label><input id="name" bind:value={form.name} required /></div>
      <div class="field"><label for="nisn">NISN</label><input id="nisn" bind:value={form.nisn} required /></div>
      <div class="field"><label for="gender">Gender</label>
        <select id="gender" bind:value={form.gender}><option value="L">Laki-laki</option><option value="P">Perempuan</option></select>
      </div>
      <div class="field"><label for="address">Alamat</label><textarea id="address" bind:value={form.address} required></textarea></div>
      <div class="field"><label for="phone">No. HP</label><input id="phone" bind:value={form.phone} required /></div>
      <div class="field"><label for="class_id">Class ID</label><input id="class_id" type="number" min="1" bind:value={form.class_id} required /><div class="error muted" style="color:var(--muted)">Minta Class ID ke admin.</div></div>
      <div class="field"><label for="email">Email</label><input id="email" type="email" bind:value={form.email} required /></div>
      <div class="field"><label for="password">Password</label><input id="password" type="password" bind:value={form.password} minlength="6" required /></div>
      <button class="btn primary" disabled={loading} type="submit">{loading ? 'Memproses...' : 'Daftar'}</button>
    </form>
    <p class="muted">Sudah punya akun? <a class="link" href="/login">Masuk</a></p>
  </div>
</div>
<style>
  .auth-card{padding:1.5rem}
  .eyebrow{margin:0 0 .35rem;color:var(--accent);font-weight:700;font-size:.85rem;text-transform:uppercase;letter-spacing:.06em}
  h1{margin:0;font-size:1.8rem;letter-spacing:-.02em}
  .link{color:var(--accent);font-weight:700}
</style>
