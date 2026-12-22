<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.subjects;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"name_subject":"","semester":""});
  const columns=[{"key":"id_subject","label":"ID"},{"key":"name_subject","label":"Nama"},{"key":"semester","label":"Semester"}];
  const rowHref = (row:any) => '/admin/subjects/' + row.id_subject;
  const fields=[{"key":"name_subject","label":"Nama Subject"},{"key":"semester","label":"Semester"}];
  function reset(){ form = { id:'', name_subject:'',semester:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_subject), name_subject: row.name_subject ?? '',semester: row.semester ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {name_subject:form.name_subject,semester:form.semester};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_subject)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Subjects" description="Kelola mata pelajaran." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} {rowHref} />
