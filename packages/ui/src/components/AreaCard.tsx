import { Children, isValidElement, type ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { type Tone, tones } from './tones';

/** Props of {@link AreaCard}. */
export interface AreaCardProps {
  name: string;
  /** Level of the name in the page, 3 by default. */
  level?: 2 | 3;
  /** Id of the link of the name, such as to move the focus there. */
  linkId?: string;
  /** Where the name leads. The whole card is not a link: it holds controls. */
  href: string;
  /** A FlowChain. */
  chain: ReactNode;
  /** A StatusBadge. */
  status?: ReactNode;
  /** Such as the last run. */
  meta?: string;
  /** A Switch or a Menu. */
  actions?: ReactNode;
  /** The block dries up. Say it in words too, with `status`. */
  isPaused?: boolean;
  /** The syrup of this AREA. */
  tone?: Tone;
  /** The AREA cannot run until someone acts: the block turns grenadine, even when paused. */
  needsAction?: boolean;
  /** What the AREA does, in a sentence. */
  description?: string;
  /** The services in order, in words. */
  services?: string;
  /** Why it needs an action. */
  notice?: string;
  /** The action it needs, such as a button that reconnects a service. */
  callToAction?: ReactNode;
}

/** Widths and lengths of the drips under a block: left edge, width, length. */
const drips = [
  {
    at: 'left-[33%]',
    drops: [
      [0, 26, 40],
      [42, 16, 20],
    ],
  },
  {
    at: 'left-[71%]',
    drops: [
      [0, 16, 18],
      [32, 28, 46],
      [76, 15, 15],
    ],
  },
  {
    at: 'left-[70%]',
    drops: [
      [0, 24, 30],
      [40, 15, 16],
    ],
  },
] as const;

/** The same AREA always drips the same way. */
function dripsOf(name: string) {
  const sum = [...name].reduce((total, letter) => total + letter.charCodeAt(0), 0);
  return drips[sum % drips.length] ?? drips[0];
}

/** One AREA of a list, as a block of its syrup. Put blocks in an {@link AreaStack}. */
export function AreaCard({
  name,
  level = 3,
  linkId,
  href,
  chain,
  status,
  meta,
  actions,
  isPaused = false,
  tone = 'mandarine',
  needsAction = false,
  description,
  services,
  notice,
  callToAction,
}: AreaCardProps) {
  const Title = `h${level}` as const;
  const colour: Tone = needsAction ? 'grenadine' : tone;
  const dry = isPaused && !needsAction;
  const { at, drops } = dripsOf(name);
  return (
    <article
      data-area-block=""
      data-paused={dry || undefined}
      className={`${tones[dry ? 'off' : colour]} relative rounded-block bg-off px-[30px] pt-[28px] pb-[32px] text-(--tone-ink) [--creux-ink:#e9cdd4] [--creux:var(--area-cassis)] data-paused:[--creux-ink:var(--area-off-ink)] motion-safe:animate-monte motion-safe:transition-transform motion-safe:duration-enter motion-safe:ease-ressort motion-safe:hover:-translate-y-[3px] [&_:focus-visible]:outline-(--tone-ink)`}
    >
      {/* The colour pours from the switch, and dries back into it. */}
      <span
        aria-hidden="true"
        className={`${tones[colour]} absolute inset-0 rounded-[inherit] bg-(--tone) motion-safe:transition-[clip-path] motion-safe:duration-[620ms] ${
          dry
            ? '[clip-path:circle(0%_at_calc(100%-54px)_var(--vy,42px))]'
            : '[clip-path:circle(150%_at_calc(100%-54px)_var(--vy,42px))]'
        }`}
      />
      <div className="@container relative">
        <div className="grid items-center gap-x-[28px] gap-y-[18px] @min-[720px]:grid-cols-[minmax(0,1.3fr)_minmax(0,1.05fr)_auto]">
          <div className="min-w-0">
            <Title className="font-poster text-[length:2.9rem] leading-[0.9] font-black tracking-[-0.022em] text-balance wrap-anywhere [font-stretch:64%]">
              <Link
                {...(linkId !== undefined && { id: linkId })}
                href={href}
                className="cursor-pointer rounded-chip text-inherit no-underline hover:underline"
              >
                {name}
              </Link>
            </Title>
            {description !== undefined && (
              <p className="type-body mt-2 font-medium">{description}</p>
            )}
          </div>
          <div className="min-w-0">{chain}</div>
          <div className="flex flex-wrap items-center justify-between gap-x-[22px] gap-y-3 @min-[720px]:flex-nowrap @min-[720px]:justify-end">
            <div className="flex flex-col items-start gap-[7px] @min-[720px]:items-end @min-[720px]:text-right">
              {status}
              {meta !== undefined && (
                <p className="text-[length:0.9375rem] leading-[1.3] font-medium tabular-nums">
                  {meta}
                </p>
              )}
            </div>
            {actions}
          </div>
        </div>
        {services !== undefined && (
          <p className="mt-[14px] text-[length:0.9375rem] leading-[1.4] font-semibold">
            {services}
          </p>
        )}
        {(notice !== undefined || callToAction !== undefined) && (
          <div className="mt-5 flex flex-wrap items-center justify-between gap-x-5 gap-y-[14px]">
            {notice !== undefined && <p className="flex-[1_1_320px] font-medium">{notice}</p>}
            {callToAction}
          </div>
        )}
      </div>
      <span
        aria-hidden="true"
        data-drips=""
        className={`${tones[colour]} pointer-events-none absolute top-full z-[2] h-0 origin-top-left max-[899px]:left-[62%] max-[899px]:scale-[0.55] ${at} ${
          dry ? 'opacity-0 motion-safe:transition-opacity motion-safe:delay-300' : ''
        }`}
      >
        {drops.map(([left, width, length], i) => (
          <span
            key={left}
            className={`absolute -top-px origin-top rounded-b-full bg-(--tone) before:absolute before:top-px before:right-full before:size-[12px] before:bg-[radial-gradient(circle_at_0_100%,transparent_11.5px,var(--tone)_12px)] after:absolute after:top-px after:left-full after:size-[12px] after:-scale-x-100 after:bg-[radial-gradient(circle_at_0_100%,transparent_11.5px,var(--tone)_12px)] motion-safe:transition-transform motion-safe:duration-page ${
              dry ? 'scale-y-0' : 'motion-safe:animate-goutter'
            }`}
            style={{ left, width, height: length + 1, animationDelay: `${i * -1.1}s` }}
          />
        ))}
      </span>
    </article>
  );
}

/** Props of {@link AreaStack}. */
export interface AreaStackProps {
  /** Names the list, such as "All AREAs". */
  label: string;
  /** AreaCard elements, each with a key. */
  children: ReactNode;
}

/** A list of blocks that pile up: each one drips over the next, which slides under it. */
export function AreaStack({ label, children }: AreaStackProps) {
  const blocks = Children.toArray(children).filter(isValidElement);
  return (
    <ul
      aria-label={label}
      className="isolate m-0 flex list-none flex-col p-0 [&>li+li]:-mt-[30px] [&>li+li]:[--vy:74px] [&>li+li>article]:pt-[52px] min-[640px]:[&>li+li>article]:pt-[60px] [&>li:last-child_[data-drips]]:hidden"
    >
      {blocks.map((block, i) => (
        <li key={block.key} className="relative" style={{ zIndex: blocks.length - i }}>
          {block}
        </li>
      ))}
    </ul>
  );
}
