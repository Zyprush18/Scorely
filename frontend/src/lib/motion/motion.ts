import { browser } from '$app/environment';

export async function enter(node: HTMLElement, opts: { y?: number; duration?: number; delay?: number } = {}) {
  if (!browser) return;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduce) return;
  const { animate } = await import('motion');
  animate(node, { opacity: [0, 1], transform: ['translateY(' + (opts.y ?? 10) + 'px)', 'translateY(0px)'] } as any, { duration: opts.duration ?? 0.28, delay: opts.delay ?? 0, easing: [0.22, 1, 0.36, 1] } as any);
}

export async function press(node: HTMLElement) {
  if (!browser) return () => {};
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduce) return () => {};
  const { animate } = await import('motion');
  const down = () => animate(node, { transform: 'scale(0.985)' } as any, { duration: 0.1 } as any);
  const up = () => animate(node, { transform: 'scale(1)' } as any, { duration: 0.18 } as any);
  node.addEventListener('pointerdown', down);
  node.addEventListener('pointerup', up);
  node.addEventListener('pointerleave', up);
  return () => { node.removeEventListener('pointerdown', down); node.removeEventListener('pointerup', up); node.removeEventListener('pointerleave', up); };
}
