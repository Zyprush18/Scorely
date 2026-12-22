<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { get } from 'svelte/store';
  import { claims } from '$lib/stores/session';
  import { me } from '$lib/api/endpoints';
  let data = $state<any>(null); let loading=$state(true); let err=$state('');
  const id = $derived($page.params.id ?? '');
  onMount(async()=>{ if (get(claims).role !== 'student') { loading=false; return; } try{ const res:any = await me.result(id); data = res.data ?? res; } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal memuat hasil'; } finally{loading=false;} });
</script>
<div class="page">
  <div class="page-head"><div><h1>Hasil Ujian</h1><p>Ringkasan nilai kamu.</p></div><a class="btn" href="/me/exams">Kembali</a></div>
  {#if loading}<div class="card pad"><div class="skeleton" style="height:160px"></div></div>
  {:else if err}<div class="alert error">{err}</div>
  {:else if data}
    <div class="grid cards">
      <div class="card pad"><p class="muted">Skor</p><h2 style="font-size:2rem;margin-top:.25rem">{data.score}</h2></div>
      <div class="card pad"><p class="muted">Benar</p><h2 style="font-size:2rem;margin-top:.25rem">{data.correct}</h2></div>
      <div class="card pad"><p class="muted">Total Soal</p><h2 style="font-size:2rem;margin-top:.25rem">{data.total}</h2></div>
    </div>
    <div class="card pad"><p class="muted" style="margin:0">Status</p><p style="margin:.35rem 0 0;font-weight:700">{data.status || 'Selesai'}</p></div>
  {/if}
</div>
