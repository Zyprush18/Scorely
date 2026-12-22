<script lang="ts">
  import { onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { claims } from '$lib/stores/session';
  import { me } from '$lib/api/endpoints';

  let items = $state<any[]>([]);
  let loading = $state(true); let err = $state('');

  onMount(async () => {
    if (get(claims).role !== 'student') { loading = false; return; }
    try { const res:any = await me.exams(); items = res.data ?? []; }
    catch(e:any){ err = e?.data?.errors || e?.message || 'Gagal memuat ujian'; }
    finally { loading=false; }
  });

  function badge(s:string, submitted:boolean){
    if(submitted) return {t:'Sudah submit', c:'ok'};
    if(s==='ongoing') return {t:'Berlangsung', c:'warn'};
    if(s==='upcoming') return {t:'Belum mulai', c:''};
    return {t:'Selesai', c:'danger'};
  }
</script>

<div class="page">
  <div class="page-head"><div><h1>Ujian Saya</h1><p>Daftar ujian sesuai kelas kamu.</p></div></div>
  {#if err}<div class="alert error">{err}</div>{/if}
  {#if loading}
    <div class="grid cards">{#each [1,2,3] as i}<div class="card pad"><div class="skeleton" style="height:120px"></div></div>{/each}</div>
  {:else if items.length === 0}
    <div class="empty">Belum ada ujian untuk kelas kamu.</div>
  {:else}
    <div class="grid cards" data-stagger>
      {#each items as ex}
        {const b = $derived(badge(ex.status, ex.is_submitted))}
        <a class="card pad interactive" href={'/me/exams/' + ex.id_exam}>
          <div class="row spread"><span class="badge {b.c}">{b.t}</span><span class="muted">{ex.date || ''}</span></div>
          <h3 style="margin-top:.75rem;font-size:1.1rem">{ex.name_exams}</h3>
          <p class="muted">{ex.subject?.name_subject ?? 'Mata pelajaran'}</p>
          <p class="muted" style="margin-top:.5rem">{ex.start_lesson} - {ex.end_lesson}</p>
          <div style="margin-top:1rem"><span class="btn sm">{ex.is_submitted ? 'Lihat Hasil' : 'Buka Ujian'}</span></div>
        </a>
      {/each}
    </div>
  {/if}
</div>
