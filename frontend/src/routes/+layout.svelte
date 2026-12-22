<script lang="ts">
  import '../app.css';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { session, claims } from '$lib/stores/session';
  import { logout } from '$lib/api/auth';
  import { initLenis, destroyLenis } from '$lib/motion/lenis';
  import { enter } from '$lib/motion/motion';
  import { onMount } from 'svelte';

  let { children } = $props();
  let open = $state(false);
  let mainEl = $state<HTMLElement | null>(null);

  const role = $derived($claims.role);
  const authed = $derived(!!$session?.token);
  const publicPath = $derived($page.url.pathname === '/login' || $page.url.pathname === '/register');

  const navs = $derived.by(() => {
    if (role === 'admin') return [
      { href: '/admin', label: 'Dashboard' },
      { href: '/admin/users', label: 'Users' },
      { href: '/admin/students', label: 'Students' },
      { href: '/admin/teachers', label: 'Teachers' },
      { href: '/admin/classes', label: 'Classes' },
      { href: '/admin/subjects', label: 'Subjects' },
      { href: '/admin/exams', label: 'Exams' }
    ];
    if (role === 'teacher') return [
      { href: '/teacher/exams', label: 'Exam Saya' }
    ];
    if (role === 'student') return [
      { href: '/me/exams', label: 'Ujian' },
      { href: '/me/profile', label: 'Profil' }
    ];
    return [];
  });

  onMount(() => {
    initLenis();
    return () => { destroyLenis(); };
  });

  $effect(() => {
    const path = $page.url.pathname;
    const home = role === 'admin' ? '/admin' : role === 'teacher' ? '/teacher/exams' : role === 'student' ? '/me/exams' : '/login';
    if (!authed) {
      if (!publicPath && path !== '/login') goto('/login');
      return;
    }
    if (!role) { if (path !== '/login') { session.clear(); goto('/login'); } return; }
    if (publicPath) { if (path !== home) goto(home); return; }
    if (role === 'admin' && path.startsWith('/me')) { goto('/admin'); return; }
    if (role === 'teacher' && path.startsWith('/me')) { goto('/teacher/exams'); return; }
    if (role === 'student' && (path.startsWith('/admin') || path.startsWith('/teacher'))) { goto('/me/exams'); return; }
    if (role !== 'admin' && path.startsWith('/admin')) { goto(home); return; }
    if (!(role === 'teacher' || role === 'admin') && path.startsWith('/teacher')) { goto(home); }
  });

  $effect(() => {
    $page.url.pathname;
    open = false;
    if (mainEl) enter(mainEl, { y: 8, duration: 0.24 });
  });

  async function onLogout() {
    await logout();
    goto('/login');
  }
</script>

<svelte:head>
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous" />
  <link href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap" rel="stylesheet" />
</svelte:head>

{#if publicPath}
  <div class="public-shell">
    <div class="public-bg"></div>
    <main class="public-main" bind:this={mainEl}>
      {@render children()}
    </main>
  </div>
{:else}
  <div class="app-shell">
    <aside class:open={open} class="sidebar">
      <div class="brand">
        <div class="mark">S</div>
        <div>
          <strong>Scorely</strong>
          <div class="muted small">School Exam Platform</div>
        </div>
      </div>
      <nav class="nav">
        {#each navs as item (item.href)}
          <a href={item.href} class:active={$page.url.pathname === item.href || $page.url.pathname.startsWith(item.href + '/')} onclick={() => (open = false)}>
            <span class="dot"></span>{item.label}
          </a>
        {/each}
      </nav>
      <div class="sidebar-foot">
        <div class="muted small">Masuk sebagai</div>
        <div class="role-pill">{role || '-'}</div>
      </div>
    </aside>
    {#if open}
      <button class="backdrop" aria-label="Tutup menu" onclick={() => (open = false)}></button>
    {/if}
    <div class="app-main">
      <header class="topbar">
        <button class="btn ghost menu-btn" aria-label="Buka menu" onclick={() => (open = !open)}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M4 12h16M4 17h16"/></svg>
        </button>
        <div class="topbar-title">
          <span class="muted small">Scorely</span>
          <strong>{navs.find((n) => $page.url.pathname.startsWith(n.href))?.label ?? 'Dashboard'}</strong>
        </div>
        <div class="row">
          <span class="badge ok hide-mobile">{role}</span>
          <button class="btn sm" onclick={onLogout}>Logout</button>
        </div>
      </header>
      <main class="content" bind:this={mainEl}>
        {@render children()}
      </main>
    </div>
  </div>
{/if}

<style>
  .public-shell{min-height:100dvh;display:grid;place-items:center;padding:1.5rem;position:relative;overflow:hidden}
  .public-bg{position:absolute;inset:0;background:radial-gradient(circle at 15% 20%, #dff1ed 0, transparent 35%),radial-gradient(circle at 85% 20%, #eef5f2 0, transparent 30%),linear-gradient(180deg,#f7faf9,#eef3f1)}
  .public-main{position:relative;width:min(100%,460px)}
  .app-shell{min-height:100dvh;display:grid;grid-template-columns:280px 1fr}
  .sidebar{background:#fbfdfc;border-right:1px solid var(--line);padding:1.25rem;display:flex;flex-direction:column;gap:1.25rem;position:sticky;top:0;height:100dvh}
  .brand{display:flex;gap:.75rem;align-items:center;padding:.25rem .25rem .5rem}
  .mark{width:40px;height:40px;border-radius:12px;background:var(--accent);color:#fff;display:grid;place-items:center;font-weight:800}
  .small{font-size:.82rem}
  .nav{display:grid;gap:.25rem}
  .nav a{display:flex;align-items:center;gap:.75rem;padding:.75rem .85rem;border-radius:10px;color:var(--muted);font-weight:600;transition:all .18s var(--ease)}
  .nav a:hover{background:var(--bg-soft);color:var(--text);transform:translateX(2px)}
  .nav a.active{background:var(--accent-2);color:var(--accent-ink)}
  .dot{width:6px;height:6px;border-radius:999px;background:currentColor;opacity:.45}
  .sidebar-foot{margin-top:auto;padding:1rem;border:1px solid var(--line);border-radius:12px;background:var(--surface)}
  .role-pill{margin-top:.25rem;font-weight:700;text-transform:capitalize}
  .app-main{min-width:0}
  .topbar{position:sticky;top:0;z-index:20;display:flex;align-items:center;gap:1rem;justify-content:space-between;padding:.9rem 1.25rem;background:rgba(247,248,247,.82);backdrop-filter:blur(10px);border-bottom:1px solid var(--line)}
  .topbar-title{display:grid;line-height:1.2;margin-right:auto}
  .menu-btn{display:none}
  .content{padding:0 1.25rem 2rem}
  .backdrop{display:none}
  @media (max-width: 900px){
    .app-shell{grid-template-columns:1fr}
    .sidebar{position:fixed;left:0;top:0;bottom:0;width:min(300px,86vw);z-index:40;transform:translateX(-105%);transition:transform .22s var(--ease);height:auto}
    .sidebar.open{transform:translateX(0)}
    .menu-btn{display:inline-flex}
    .backdrop{display:block;position:fixed;inset:0;background:rgba(23,33,31,.2);border:0;z-index:30}
    .hide-mobile{display:none}
    .content{padding:0 1rem 2rem}
  }
</style>
