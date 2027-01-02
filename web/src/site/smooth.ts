/**
 * Smooths the wheel and the trackpad on the public pages, and guides them through the scenes of the home
 * page. Loaded after the page, which needs none of it. What does the work is not downloaded where a finger
 * scrolls, nor for a person who asked for less motion.
 */
if (window.matchMedia('(pointer: fine) and (prefers-reduced-motion: no-preference)').matches) {
  import('./glide');
}
