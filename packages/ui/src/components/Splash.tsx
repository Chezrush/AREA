import { useEffect, useLayoutEffect, useRef } from 'react';

/** The strokes of the logo, in the order they fall, with the delay of each in milliseconds. */
const strokes = [
  { d: 'M4 42L20 12.5', delay: 0 },
  { d: 'M30.5 42V4', delay: 110 },
  { d: 'M46.5 42V4H59A10.75 10.75 0 0 1 59 25.5H46.5M58.5 25.5L69.5 42', delay: 1160 },
  { d: 'M85.5 42V4H105.5M85.5 42H105.5M85.5 23H102.5', delay: 1250 },
  { d: 'M120 42L136 12.5', delay: 1340 },
  { d: 'M146.5 42V4', delay: 1450 },
];

/** The waves that end the launch. The last one has the colour of the first screen, which follows. */
const waves = [
  { color: 'bg-litchi', delay: 2620 },
  { color: 'bg-curacao', delay: 2700 },
  { color: 'bg-ground', delay: 2800 },
];

/** How long the launch lasts, and how long the still logo stays when motion is reduced. */
const LAUNCH_MS = 3420;
const STILL_MS = 1200;

const isStill = () =>
  typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Props of {@link Splash}. */
export interface SplashProps {
  /** Announced, such as "AREA, loading". */
  label: string;
  /** Plays the launch to its end, then is called. Without it the logo stays while loading. */
  onDone?: () => void;
}

/** The screen of the launch: the logo falls stroke by stroke on a mandarin ground. */
export function Splash({ label, onDone }: SplashProps) {
  const ref = useRef<HTMLDivElement>(null);
  const hasEnd = onDone !== undefined;
  const done = useRef(onDone);
  done.current = onDone;

  useLayoutEffect(() => {
    const root = ref.current;
    if (!root || isStill()) return;
    const running = [
      ...[...root.querySelectorAll<SVGElement>('[data-stroke]')].map((stroke) =>
        stroke.animate?.(
          [
            { transform: 'translateY(-96px) scaleY(1.7)', opacity: 0 },
            { transform: 'translateY(0) scale(1.3, 0.45)', opacity: 1, offset: 0.64 },
            { transform: 'scale(0.9, 1.12)', offset: 0.84 },
            { transform: 'none' },
          ],
          { duration: 500, delay: Number(stroke.dataset.stroke), fill: 'backwards' },
        ),
      ),
      ...[...root.querySelectorAll<HTMLElement>('[data-wave]')].map((wave) =>
        wave.animate?.(
          [{ clipPath: 'circle(0% at 50% 47%)' }, { clipPath: 'circle(150% at 50% 47%)' }],
          {
            duration: 620,
            delay: Number(wave.dataset.wave),
            easing: 'cubic-bezier(0.5, 0, 0.1, 1)',
            fill: 'both',
          },
        ),
      ),
    ];
    return () => {
      for (const animation of running) animation?.cancel();
    };
  }, []);

  useEffect(() => {
    if (!hasEnd) return;
    const timer = setTimeout(() => done.current?.(), isStill() ? STILL_MS : LAUNCH_MS);
    return () => clearTimeout(timer);
  }, [hasEnd]);

  return (
    <div
      ref={ref}
      role="status"
      className="fixed inset-0 z-50 flex items-center justify-center overflow-hidden bg-mandarine text-cassis"
    >
      <span className="sr-only">{label}</span>
      <svg
        aria-hidden="true"
        viewBox="0 0 150.5 46"
        className="w-[min(308px,72vw)] overflow-visible"
        fill="none"
        stroke="currentColor"
        strokeWidth="8"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        {strokes.map((stroke) => (
          <path
            key={stroke.d}
            d={stroke.d}
            data-stroke={stroke.delay}
            className="origin-bottom [transform-box:fill-box]"
          />
        ))}
      </svg>
      {hasEnd &&
        waves.map((wave) => (
          <span
            key={wave.color}
            aria-hidden="true"
            data-wave={wave.delay}
            className={`absolute inset-0 ${wave.color} [clip-path:circle(0%_at_50%_47%)]`}
          />
        ))}
    </div>
  );
}
