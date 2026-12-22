<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.majors;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"name_major":"","code_major":""});
  const columns=[{"key":"id_major","label":"ID"},{"key":"name_major","label":"Nama Jurusan"},{"key":"code_major","label":"Kode"}];
  const fields=[{"key":"name_major","label":"Nama Major"},{"key":"code_major","label":"Kode Major"}];
  function reset(){ form = { id:'', name_major:'',code_major:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_major), name_major: row.name_major ?? '',code_major: row.code_major ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {name_major:form.name_major,code_major:form.code_major};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_major)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Majors" description="Kelola jurusan." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
