/** True when the user asked the system to reduce motion. Every animation must respect this. */
export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined') return true; // server render: no motion
  return window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;
}
