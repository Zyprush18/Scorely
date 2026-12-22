<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.roles;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({"name_role":"","code_role":""});
  const columns=[{"key":"id_role","label":"ID"},{"key":"name_role","label":"Nama"},{"key":"code_role","label":"Kode"}];
  const fields=[{"key":"name_role","label":"Name Role"},{"key":"code_role","label":"Code Role"}];
  function reset(){ form = { id:'', name_role:'',code_role:'' }; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows = res.data ?? []; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form = { id:String(row.id_role), name_role: row.name_role ?? '',code_role: row.code_role ?? '' }; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload:any = {name_role:form.name_role,code_role:form.code_role};
    if(form.id) await api.update(form.id, payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_role)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Roles" description="Kelola role user." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
