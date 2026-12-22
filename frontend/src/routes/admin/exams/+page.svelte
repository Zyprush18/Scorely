<script lang="ts">
  import { onMount } from 'svelte';
  import { admin } from '$lib/api/endpoints';
  let rows=$state<any[]>([]); let loading=$state(true); let err=$state('');
  async function load(){ loading=true; err=''; try{ const res:any=await admin.exams.list(); rows=res.data??[]; } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
</script>
<div class="page">
  <div class="page-head"><div><h1>Exams</h1><p>Daftar semua ujian (admin).</p></div></div>
  {#if err}<div class="alert error">{err}</div>{/if}
  <div class="card">
    {#if loading}<div class="pad"><div class="skeleton" style="height:160px"></div></div>
    {:else if !rows.length}<div class="empty" style="margin:1rem">Belum ada exam.</div>
    {:else}
      <div class="table-wrap" style="border:0"><table><thead><tr><th>ID</th><th>Nama</th><th>Subject</th><th>Tanggal</th><th>Jam</th><th>Class</th><th>Aksi</th></tr></thead><tbody>
        {#each rows as r (r.id_exam)}
          <tr>
            <td>{r.id_exam}</td>
            <td>{r.name_exam || r.name_exams || '-'}</td>
            <td>{r.subject?.name_subject ?? '-'}</td>
            <td>{(r.date||'').slice(0,10)}</td>
            <td>{r.start_lesson} - {r.end_lesson}</td>
            <td>{r.class_id}</td>
            <td class="row"><a class="btn sm" href={'/admin/exams/' + r.id_exam + '/questions'}>Lihat Soal</a></td>
          </tr>
        {/each}
      </tbody></table></div>
    {/if}
  </div>
</div>
