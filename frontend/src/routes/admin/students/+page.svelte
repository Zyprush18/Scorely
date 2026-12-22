<script lang="ts">
  import { onMount } from 'svelte';
  import CrudPage from '$lib/components/ui/CrudPage.svelte';
  import { admin } from '$lib/api/endpoints';
  const api = admin.students;
  let rows=$state<any[]>([]); let loading=$state(true); let error=$state(''); let saving=$state(false);
  let form=$state<any>({id:'',name:'',nisn:'',gender:'L',address:'',phone:'',class_id:'',user_id:''});
  const columns=[{key:'id_student',label:'ID'},{key:'name',label:'Nama'},{key:'nisn',label:'NISN'},{key:'class_id',label:'Class'}];
  const fields=[{key:'name',label:'Nama'},{key:'nisn',label:'NISN'},{key:'gender',label:'Gender (L/P)'},{key:'address',label:'Alamat',type:'textarea',full:true},{key:'phone',label:'Phone'},{key:'class_id',label:'Class ID',type:'number'},{key:'user_id',label:'User ID',type:'number'}];
  function reset(){ form={id:'',name:'',nisn:'',gender:'L',address:'',phone:'',class_id:'',user_id:''}; }
  async function load(){ loading=true; error=''; try{ const res:any = await api.list(); rows=res.data??[]; } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal memuat'; } finally{loading=false;} }
  onMount(load);
  function onNew(){ reset(); }
  function onEdit(row:any){ form={id:String(row.id_student),name:row.name??'',nisn:row.nisn??'',gender:row.gender??'L',address:row.address??'',phone:String(row.phone??''),class_id:String(row.class_id??''),user_id:String(row.user_id??'')}; window.scrollTo({top:0,behavior:'smooth'}); }
  async function onSave(e:SubmitEvent){ e.preventDefault(); saving=true; error=''; try{
    const payload={name:form.name,nisn:form.nisn,gender:form.gender,address:form.address,phone:form.phone,class_id:Number(form.class_id),user_id:Number(form.user_id)};
    if(form.id) await api.update(form.id,payload); else await api.create(payload);
    reset(); await load();
  } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal menyimpan'; } finally{saving=false;} }
  async function onDelete(row:any){ if(!confirm('Hapus data ini?')) return; try{ await api.remove(String(row.id_student)); await load(); } catch(e:any){ error=e?.data?.errors||e?.message||'Gagal hapus'; } }
</script>
<CrudPage title="Students" description="Kelola data siswa (admin)." {columns} {rows} {loading} {error} {fields} bind:form={form} {saving} {onNew} {onEdit} {onSave} {onDelete} />
