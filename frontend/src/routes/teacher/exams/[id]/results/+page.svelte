<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { teacher } from '$lib/api/endpoints';
  let rows = $state<any[]>([]); let loading=$state(true); let err=$state('');
  const id = $derived($page.params.id ?? '');
  onMount(async()=>{ try{ const res:any = await teacher.results(id); rows = res.data ?? []; } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal memuat hasil'; } finally{loading=false;} });
</script>
<div class="page">
  <div class="page-head"><div><h1>Hasil Exam #{id}</h1><p>Rekap nilai siswa.</p></div><a class="btn" href="/teacher/exams">Kembali</a></div>
  {#if err}<div class="alert error">{err}</div>{/if}
  <div class="card">
    {#if loading}<div class="pad"><div class="skeleton" style="height:140px"></div></div>
    {:else if !rows.length}<div class="empty" style="margin:1rem">Belum ada hasil.</div>
    {:else}
      <div class="table-wrap" style="border:0"><table><thead><tr><th>Siswa</th><th>Skor</th><th>Benar</th><th>Total</th></tr></thead><tbody>
        {#each rows as r, i (r.student_id ?? i)}
          <tr><td>{r.student_name ?? r.name ?? r.student_id}</td><td>{r.score}</td><td>{r.correct}</td><td>{r.total}</td></tr>
        {/each}
      </tbody></table></div>
    {/if}
  </div>
</div>
