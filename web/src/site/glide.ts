import Lenis from 'lenis';
import { createSteps } from './steps';

const lenis = new Lenis({
  autoRaf: true,
  // The strip of templates, and a scene too small for its text, scroll inside.
  allowNestedScroll: true,
  // "false" when the page must not glide: a step took the event, or it is left to the browser.
  virtualScroll: ({ event, deltaX, deltaY }) => {
    // Zoomed with two fingers, the browser alone can move the view inside the page.
    if ((window.visualViewport?.scale ?? 1) > 1) return false;
    return !(event instanceof WheelEvent) || step(event, deltaX, deltaY);
  },
});
const step = createSteps(lenis);

// A key moves the focus or the page: what is left of the glide must not pull it back.
window.addEventListener('keydown', () => lenis.reset(), { capture: true });
// Nor must it undo the scroll bar, a link to a part of the page or a search in it.
window.addEventListener('scroll', () => {
  const isOurs = Math.abs(window.scrollY - lenis.animatedScroll) <= 2;
  if (lenis.isScrolling === 'smooth' && !isOurs) lenis.reset();
});
