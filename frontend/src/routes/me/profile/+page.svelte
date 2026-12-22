<script lang="ts">
  import { onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { claims } from '$lib/stores/session';
  import { me } from '$lib/api/endpoints';

  let form = $state({ name:'', nisn:'', gender:'L', address:'', phone:'', class_id:'' });
  let loading = $state(true); let saving = $state(false); let msg=''; let err='';

  onMount(async () => {
    if (get(claims).role !== 'student') { loading = false; return; }
    try {
      const res: any = await me.profile();
      const d = res.data ?? res;
      form = { name:d.name||'', nisn:d.nisn||'', gender:d.gender||'L', address:d.address||'', phone:String(d.phone||''), class_id:String(d.class_id||d.class?.id_class||'') };
    } catch (e:any) { err = e?.data?.errors || e?.message || 'Gagal memuat profil'; }
    finally { loading=false; }
  });

  async function save(e: SubmitEvent) {
    e.preventDefault(); saving=true; err=''; msg='';
    try {
      await me.updateProfile({ ...form, class_id:Number(form.class_id) });
      msg = 'Profil berhasil diperbarui.';
    } catch (e:any) { err = e?.data?.errors || e?.message || 'Gagal menyimpan'; }
    finally { saving=false; }
  }
</script>

<div class="page">
  <div class="page-head"><div><h1>Profil Saya</h1><p>Perbarui data diri siswa.</p></div></div>
  {#if loading}<div class="card pad"><div class="skeleton" style="height:220px"></div></div>
  {:else}
  <div class="card pad" style="max-width:760px">
    {#if err}<div class="alert error" style="margin-bottom:1rem">{err}</div>{/if}
    {#if msg}<div class="alert ok" style="margin-bottom:1rem">{msg}</div>{/if}
    <form class="grid" style="grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:1rem" onsubmit={save}>
      <div class="field"><label for="name">Nama</label><input id="name" bind:value={form.name} required /></div>
      <div class="field"><label for="nisn">NISN</label><input id="nisn" bind:value={form.nisn} required /></div>
      <div class="field"><label for="gender">Gender</label><select id="gender" bind:value={form.gender}><option value="L">Laki-laki</option><option value="P">Perempuan</option></select></div>
      <div class="field"><label for="phone">No. HP</label><input id="phone" bind:value={form.phone} required /></div>
      <div class="field"><label for="class_id">Class ID</label><input id="class_id" type="number" bind:value={form.class_id} required /></div>
      <div class="field" style="grid-column:1/-1"><label for="address">Alamat</label><textarea id="address" bind:value={form.address} required></textarea></div>
      <div style="grid-column:1/-1"><button class="btn primary" disabled={saving}>{saving ? 'Menyimpan...' : 'Simpan Perubahan'}</button></div>
    </form>
  </div>
  {/if}
</div>
