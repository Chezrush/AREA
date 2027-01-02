import type Lenis from 'lenis';

/** What the visitor picked, kept from one visit to the next: "free", or nothing for the steps. */
const KEY = 'area.scroll';

/** Runs the button that leaves the steps, and shows it. */
function createSwitch(): { isFree: () => boolean } {
  const button = document.querySelector<HTMLElement>('[data-steps-switch]');
  let isFree = false;
  const show = () => {
    if (button) button.dataset.stepsSwitch = isFree ? 'free' : 'steps';
  };
  try {
    isFree = window.localStorage.getItem(KEY) === 'free';
  } catch {
    // Storage can be blocked by the browser settings; the choice then lasts as long as the page.
  }
  show();
  button?.removeAttribute('hidden');
  button?.addEventListener('click', () => {
    isFree = !isFree;
    show();
    try {
      if (isFree) window.localStorage.setItem(KEY, 'free');
      else window.localStorage.removeItem(KEY);
    } catch {
      // See above.
    }
  });
  return { isFree: () => isFree };
}

/** One step, in seconds. */
const DURATION = 1.4;
/** The part of a step after which the hand can ask for the next one: the page is almost there. */
const SETTLED = 0.85;
/** Leaves and lands without a jolt (the "smootherstep" curve), a little longer to land than to leave. */
const easing = (time: number) => {
  const t = time ** 0.8;
  return t ** 3 * (t * (6 * t - 15) + 10);
};

/**
 * Tells a new move of the hand from the end of the last one: a trackpad goes on sending events for a second
 * or more after the fingers left it, weaker and weaker, and they must not play another step.
 *
 * @returns Whether an event, which moves by `delta` pixels at `time`, starts a new move.
 */
export function createGesture(): (delta: number, time: number) => boolean {
  let recent: { delta: number; speed: number }[] = [];
  let last = Number.NEGATIVE_INFINITY;
  let peak = 0;
  let isWeaker = false;
  return (delta, time) => {
    const size = Math.abs(delta);
    const pause = time - last;
    const isLate = pause > 200;
    // A busy page gets several events as one, which is larger but not faster. After a pause, the time says nothing.
    const speed = size / (isLate ? 16 : Math.max(pause, 8));
    const isNew =
      isLate ||
      // The hand turned back.
      recent.some((other) => other.delta * delta < 0) ||
      // It pushed again. Before the peak, it is the same move, which only speeds up.
      (isWeaker && speed > 2.5 * Math.min(...recent.map((other) => other.speed)) + 0.25) ||
      // The notches of a mouse wheel that keeps turning are all the same.
      (size >= 40 && recent.length > 1 && recent.slice(-2).every((other) => other.delta === delta));
    recent = isNew ? [{ delta, speed }] : [...recent.slice(-5), { delta, speed }];
    peak = isNew ? speed : Math.max(peak, speed);
    isWeaker = !isNew && (isWeaker || speed < peak * 0.6);
    last = time;
    return isNew;
  };
}

/**
 * Where the wheel leads from a position, or nothing where the page scrolls freely: after the last stop.
 *
 * @param stops - Positions of the steps, in order.
 * @param at - Position of the page.
 * @param delta - What the wheel asks for, in pixels.
 * @param near - How far from a stop the page is already there.
 */
export function stopFrom(
  stops: number[],
  at: number,
  delta: number,
  near: number,
): number | undefined {
  if (delta > 0) return stops.find((stop) => stop > at + near);
  const end = stops.at(-1) ?? 0;
  // Back from the rest of the page: the last scene stops it.
  if (at > end + near) return at + delta > end ? undefined : end;
  return stops.filter((stop) => stop < at - near).at(-1);
}

/**
 * The positions where a scene of the home page is whole. The parts of the run are between its
 * animations in `site.css`, on the same timeline; the last one is the next scene, once its corners are square.
 */
function stopsOf(run: Element, build: Element): number[] {
  const screen = window.innerHeight;
  const { top, height } = run.getBoundingClientRect();
  const start = window.scrollY + top - screen;
  const parts = [0.115, 0.365, 0.664, 1.012].map((part) => start + part * (height + screen));
  return [0, ...parts, window.scrollY + build.getBoundingClientRect().bottom].map(Math.round);
}

/**
 * Guides the wheel through the scenes of the home page, where they stay in place: one move of the hand
 * plays one step, unless the visitor picked a plain scroll. The scroll bar, the keyboard and the links still go anywhere.
 *
 * @returns Whether the page is free to glide with an event, which moves by `deltaX` and `deltaY` pixels.
 */
export function createSteps(
  lenis: Lenis,
): (event: WheelEvent, deltaX: number, deltaY: number) => boolean {
  const run = document.querySelector('.site-hold-run');
  const build = document.querySelector('.site-hold-build');
  // As in `site.css`: elsewhere, the scenes follow one another as any page.
  const pinned = window.matchMedia('(min-width: 64rem) and (min-height: 40.5rem)');
  const isSupported = CSS.supports('(animation-timeline: view()) and (timeline-scope: --a)');
  const isNewGesture = createGesture();
  const choice = run && build && isSupported ? createSwitch() : undefined;
  /** The step that plays, or the last one, until the page glides. */
  let step: { goal: number; direction: number; until: number } | undefined;
  /** The hand moved again during the step: the next one plays if it still does at the end. */
  let isAsked = false;
  /** The page leaves the steps: the last one no longer says where it is. */
  const glide = () => {
    step = undefined;
    isAsked = false;
    return true;
  };

  return (event, deltaX, deltaY) => {
    if (!run || !build || !choice || !pinned.matches || choice.isFree()) return glide();
    if (event.ctrlKey) return true;
    const isMoving = lenis.isScrolling === 'smooth';
    const isPlaying = step !== undefined && isMoving && event.timeStamp < step.until;
    const isSideways = Math.abs(deltaX) >= Math.abs(deltaY);
    const scene = event.target instanceof Element && event.target.closest('.site-story > section');
    if (!isPlaying) {
      if (isSideways) return scene ? false : glide();
      // Its text is too large for the screen: it scrolls inside first.
      if (scene && scene.scrollHeight > scene.clientHeight + 1) return glide();
    }
    // The browser already scrolls with this move, and nothing can stop it.
    if (!event.cancelable) return false;

    const isNew = !isSideways && isNewGesture(deltaY, event.timeStamp);
    if (step) {
      isAsked ||= isNew;
      const isBack = deltaY * step.direction < 0 && Math.abs(deltaY) > 4;
      if (isPlaying ? isSideways || !isBack : !isAsked) {
        event.preventDefault();
        return false;
      }
    }
    const at = isMoving ? (step?.goal ?? lenis.targetScroll) : lenis.scroll;
    const goal = stopFrom(stopsOf(run, build), at, deltaY, window.innerHeight * 0.05);
    // Coming from the rest of the page, it is already fast: it slows down from there.
    const isFast = isMoving && !step;
    if (goal === undefined) return glide();
    isAsked = false;
    event.preventDefault();
    const until = event.timeStamp + DURATION * SETTLED * 1000;
    step = { goal, direction: Math.sign(deltaY), until };
    lenis.scrollTo(goal, isFast ? {} : { duration: DURATION, easing });
    return false;
  };
}
