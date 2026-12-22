import { browser } from '$app/environment';

export async function reveal(node: HTMLElement, opts: { y?: number; delay?: number; stagger?: number } = {}) {
  if (!browser) return;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduce) return;
  const gsapMod = await import('gsap');
  const { ScrollTrigger } = await import('gsap/ScrollTrigger');
  const gsap = gsapMod.gsap || gsapMod.default;
  gsap.registerPlugin(ScrollTrigger);
  const items = node.dataset.stagger ? Array.from(node.children) : [node];
  gsap.fromTo(items, { autoAlpha: 0, y: opts.y ?? 18 }, {
    autoAlpha: 1, y: 0, duration: 0.55, ease: 'power2.out',
    delay: opts.delay ?? 0, stagger: opts.stagger ?? (node.dataset.stagger ? 0.06 : 0),
    scrollTrigger: { trigger: node, start: 'top 88%' }
  });
}
