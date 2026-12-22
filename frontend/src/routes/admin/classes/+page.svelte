<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.classes;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"name_class":"","level_id":"","major_id":""});
  const columns=[{"key":"id_class","label":"ID"},{"key":"name_class","label":"Kelas"},{"key":"level_id","label":"Level ID"},{"key":"major_id","label":"Major ID"}];
  const fields=[{"key":"name_class","label":"Nama Kelas"},{"key":"level_id","label":"Level ID","type":"number"},{"key":"major_id","label":"Major ID","type":"number"}];
  function reset(){ form = { id:'', name_class:'',level_id:'',major_id:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_class), name_class: row.name_class ?? '',level_id: row.level_id ?? '',major_id: row.major_id ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {name_class:form.name_class,level_id:Number(form.level_id),major_id:Number(form.major_id)};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_class)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Classes" description="Kelola kelas." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
