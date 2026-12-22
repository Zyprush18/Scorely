<script lang="ts">
  import { onMount } from 'svelte';
  import { teacher } from '$lib/api/endpoints';
  let rows=$state<any[]>([]); let loading=$state(true); let err=$state('');
  let form=$state<any>({id:'',subject_id:'',name_exams:'',dates:'',start_lesson:'',end_lesson:'',class_id:''});
  let saving=$state(false);
  async function load(){ loading=true; err=''; try{ const res:any=await teacher.exams(); rows=res.data??[]; } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function edit(r:any){ form={id:String(r.id_exam),subject_id:String(r.teacher_subject_id||''),name_exams:r.name_exams||'',dates:(r.date||'').slice(0,10),start_lesson:(r.start_lesson||'').slice(0,5),end_lesson:(r.end_lesson||'').slice(0,5),class_id:String(r.class_id||'')}; window.scrollTo({top:0,behavior:'smooth'}); }
  function reset(){ form={id:'',subject_id:'',name_exams:'',dates:'',start_lesson:'',end_lesson:'',class_id:''}; }
  async function save(e:SubmitEvent){ e.preventDefault(); saving=true; err=''; try{
    const payload={name_exams:form.name_exams,dates:form.dates,start_lesson:form.start_lesson,end_lesson:form.end_lesson,class_id:Number(form.class_id)};
    if(form.id) await teacher.updateExam(form.id,{...payload,teacher_subject_id:Number(form.subject_id||1)});
    else await teacher.createExam(form.subject_id, {...payload});
    reset(); await load();
  } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal simpan'; } finally{saving=false;} }
  async function removeRow(r:any){ if(!confirm('Hapus exam?')) return; try{ await teacher.deleteExam(String(r.id_exam)); await load(); } catch(e:any){ err=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<div class="page">
  <div class="page-head"><div><h1>Exam Saya</h1><p>Buat dan kelola ujian.</p></div><button class="btn primary" type="button" onclick={reset}>Form Baru</button></div>
  {#if err}<div class="alert error">{err}</div>{/if}
  <div class="card pad">
    <form class="grid" style="grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:1rem" onsubmit={save}>
      <div class="field"><label for="name">Nama Exam</label><input id="name" bind:value={form.name_exams} required /></div>
      <div class="field"><label for="subject">Subject/TeacherSubject ID</label><input id="subject" bind:value={form.subject_id} required /></div>
      <div class="field"><label for="class">Class ID</label><input id="class" type="number" bind:value={form.class_id} required /></div>
      <div class="field"><label for="date">Tanggal</label><input id="date" type="date" bind:value={form.dates} required /></div>
      <div class="field"><label for="start">Mulai</label><input id="start" type="time" bind:value={form.start_lesson} required /></div>
      <div class="field"><label for="end">Selesai</label><input id="end" type="time" bind:value={form.end_lesson} required /></div>
      <div style="grid-column:1/-1"><button class="btn primary" disabled={saving}>{saving?'Menyimpan...':(form.id?'Update Exam':'Buat Exam')}</button></div>
    </form>
  </div>
  <div class="card">
    {#if loading}<div class="pad"><div class="skeleton" style="height:160px"></div></div>
    {:else if !rows.length}<div class="empty" style="margin:1rem">Belum ada exam.</div>
    {:else}
      <div class="table-wrap" style="border:0"><table><thead><tr><th>Nama</th><th>Tanggal</th><th>Jam</th><th>Class</th><th>Aksi</th></tr></thead><tbody>
        {#each rows as r (r.id_exam)}
          <tr>
            <td>{r.name_exams}</td><td>{r.date?.slice?.(0,10) ?? '-'}</td><td>{r.start_lesson} - {r.end_lesson}</td><td>{r.class_id}</td>
            <td class="row">
              <a class="btn sm" href={'/teacher/exams/'+r.id_exam+'/questions'}>Soal</a>
              <a class="btn sm" href={'/teacher/exams/'+r.id_exam+'/results'}>Hasil</a>
              <button class="btn sm" type="button" onclick={()=>edit(r)}>Edit</button>
              <button class="btn sm danger" type="button" onclick={()=>removeRow(r)}>Hapus</button>
            </td>
          </tr>
        {/each}
      </tbody></table></div>
    {/if}
  </div>
</div>
