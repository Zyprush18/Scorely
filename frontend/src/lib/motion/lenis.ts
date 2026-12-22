import { browser } from '$app/environment';

let lenis: any;
let ticker: ((t: number) => void) | null = null;

export async function initLenis() {
  if (!browser) return;
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduce) return;
  const { default: Lenis } = await import('@studio-freight/lenis');
  const gsapMod = await import('gsap');
  const { ScrollTrigger } = await import('gsap/ScrollTrigger');
  const gsap = gsapMod.gsap || gsapMod.default;
  gsap.registerPlugin(ScrollTrigger);

  lenis = new Lenis({ duration: 0.9, smoothWheel: true });
  lenis.on('scroll', ScrollTrigger.update);
  ticker = (time: number) => lenis.raf(time * 1000);
  gsap.ticker.add(ticker);
  gsap.ticker.lagSmoothing(0);
}

export async function destroyLenis() {
  if (!browser || !lenis) return;
  const gsapMod = await import('gsap');
  const gsap = gsapMod.gsap || gsapMod.default;
  if (ticker) gsap.ticker.remove(ticker);
  lenis.destroy?.();
  lenis = null;
  ticker = null;
}
