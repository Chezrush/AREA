import { Lock, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Icon } from './Icon';
import { Logo } from './Logo';
import { type Provider, providerLogos } from './ProviderLogo';
import { type Tone, tones } from './tones';

/** The size of a share image. */
const WIDTH = 1200;
const HEIGHT = 630;

/** Ground and text of each card, the same in both themes, with the discs behind the content. */
const looks = {
  mandarine: { ground: 'var(--area-mandarine)', isDark: false, blobs: 'pair' },
  orgeat: { ground: 'var(--area-orgeat)', isDark: false, blobs: 'pair' },
  pistache: { ground: 'var(--area-pistache)', isDark: false, blobs: 'corner' },
  curacao: { ground: 'var(--area-curacao)', isDark: false, blobs: 'corner' },
  litchi: { ground: 'var(--area-litchi)', isDark: false, blobs: 'none' },
  cassis: { ground: 'var(--area-cassis)', isDark: true, blobs: 'none' },
  night: { ground: '#2b0613', isDark: true, blobs: 'glow' },
} as const;

const blobs = {
  none: [],
  pair: [
    'top-[-180px] left-[900px] size-[520px] bg-[rgb(255_255_255/0.16)]',
    'top-[330px] left-[1010px] size-[300px] bg-[rgb(37_6_15/0.08)]',
  ],
  corner: ['top-[-220px] left-[880px] size-[560px] bg-[rgb(255_255_255/0.24)]'],
  glow: [
    'top-[360px] left-[-160px] size-[520px] bg-[rgb(255_122_26/0.16)]',
    'top-[-120px] left-[980px] size-[360px] bg-[rgb(98_198_255/0.12)]',
  ],
};

/** A service drawn on a card. */
export interface OgDrop {
  id: string;
  mark: string;
  color: Tone;
  /** Draws the official logo instead of the letters. */
  provider?: Provider;
}

/** A person or a team drawn on a card. */
export interface OgPerson {
  initials: string;
  color?: Tone;
}

/** Props of {@link OgCard}. */
export interface OgCardProps {
  /** The colour of the kind of card. */
  tone: keyof typeof looks;
  /** Top right, such as "Shared AREA" or the address of the site. */
  kindLabel: string;
  title: string;
  /** Written between the kind and the title in the text alternative. ":" by default. */
  separator?: string;
  description?: string;
  /** Pills above the title, such as "8 members". */
  pills?: readonly { id: string; label: string; icon: LucideIcon }[];
  /** A private content: a lock above the title. */
  isLocked?: boolean;
  /** A large portrait beside the title, for a profile. */
  portrait?: OgPerson;
  /** A coloured line under the title, such as a handle and a city. */
  subline?: string;
  /** The services in order. */
  chain?: readonly OgDrop[];
  /** Puts the chain on a line of its own above the foot, when the title leaves room. */
  isChainAbove?: boolean;
  /** Such as "+2 steps" after a long chain. */
  moreSteps?: string;
  /** Services scattered on the right, for the card of the site. */
  scatter?: readonly OgDrop[];
  owner?: OgPerson & { name: string; detail: string };
  members?: readonly (OgPerson & { id: string })[];
  moreMembers?: string;
  /** Figures at the bottom right. */
  stats?: readonly { id: string; value: string; label: string }[];
  /** The AREAs of a shared configuration, on the right. */
  list?: readonly { id: string; name: string; chain: readonly OgDrop[] }[];
  /** A pill at the bottom left, such as the slogan. */
  footnote?: { label: string; icon: LucideIcon };
  /** Width on screen; the image keeps its 1200 by 630 layout. */
  width?: number;
}

const pill =
  'inline-flex h-[48px] items-center gap-[10px] rounded-full bg-[color-mix(in_oklab,currentColor_10%,transparent)] px-[20px] text-[22px] leading-none font-bold';
const poster = 'font-poster font-black tracking-[-0.02em] [font-stretch:62%]';

function Drop({ drop, size, className = '' }: { drop: OgDrop; size: number; className?: string }) {
  return (
    <span
      className={`${tones[drop.color]} relative inline-flex size-[calc(var(--r)*2)] shrink-0 items-center justify-center rounded-full bg-(--tone) text-[length:calc(var(--r)*0.76)] leading-none font-bold tracking-[-0.045em] text-(--tone-ink) after:absolute after:inset-[11%] after:rotate-[36deg] after:rounded-full after:border-[length:calc(var(--r)*0.085)] after:border-transparent after:border-l-[rgb(255_255_255/0.6)] after:[clip-path:polygon(0_28%,50%_50%,0_72%)] ${className}`}
      style={{ ['--r' as string]: `${size}px` }}
    >
      {drop.provider ? (
        <img
          src={providerLogos[drop.provider]}
          alt=""
          className="size-[62%] rounded-full bg-orgeat object-contain p-[6%]"
        />
      ) : (
        drop.mark
      )}
    </span>
  );
}

function Person({ person, className }: { person: OgPerson; className: string }) {
  return (
    <span
      className={`${tones[person.color ?? 'orgeat']} inline-flex shrink-0 items-center justify-center rounded-full bg-(--tone) font-extrabold text-(--tone-ink) ${className}`}
    >
      {person.initials}
    </span>
  );
}

function Chain({
  drops,
  more,
  size,
  isFlat = false,
}: {
  drops: readonly OgDrop[];
  more?: string;
  size: number;
  /** Tighter and without depth, beside a portrait. */
  isFlat?: boolean;
}) {
  return (
    <div className="flex items-center">
      {drops.map((drop) => (
        <Drop
          key={drop.id}
          drop={drop}
          size={size}
          className={
            isFlat
              ? '-mr-[10px] shadow-[0_0_0_5px_var(--og-ground)]'
              : '-mr-[14px] shadow-[0_0_0_6px_var(--og-ground),0_7px_0_6px_var(--og-ground)]'
          }
        />
      ))}
      {more !== undefined && <span className="ml-[26px] text-[30px] font-bold">{more}</span>}
    </div>
  );
}

/** Positions of the scattered drops. */
const spots = [
  [784, 146],
  [944, 236],
  [824, 356],
  [1004, 416],
  [704, 466],
] as const;

/** A title longer than this takes two lines and leaves the description one. */
const LONG_TITLE = 24;

function titleSize({ title, scatter, list, portrait, isLocked, pills }: OgCardProps) {
  if (scatter || list) return 132;
  if (portrait || isLocked) return 150;
  if (title.length > LONG_TITLE) return 112;
  if (title.length > 14) return 118;
  return pills ? 160 : 148;
}

/** The space above the title, by what comes before it. */
function topSpace({ title, scatter, list, portrait, isLocked, pills }: OgCardProps) {
  if (portrait) return 'mt-[52px]';
  if (isLocked) return 'mt-[30px]';
  if (pills) return 'mt-[22px]';
  if (scatter || list) return 'mt-[40px]';
  return title.length > LONG_TITLE ? 'mt-[30px]' : 'mt-[44px]';
}

function descriptionStyle({ title, scatter, list, portrait }: OgCardProps) {
  if (scatter) return 'line-clamp-2 max-w-[18ch] text-[30px]';
  if (portrait) return 'line-clamp-2 max-w-[30ch] text-[28px]';
  if (list) return 'line-clamp-2 text-[28px]';
  if (title.length > LONG_TITLE) return 'line-clamp-1 max-w-[40ch] text-[30px]';
  return 'line-clamp-2 max-w-[30ch] text-[30px]';
}

/** The image that goes with a shared link, drawn at 1200 by 630. */
export function OgCard(props: OgCardProps) {
  const {
    tone,
    kindLabel,
    title,
    separator = ':',
    description,
    pills,
    isLocked = false,
    portrait,
    subline,
    chain,
    isChainAbove = false,
    moreSteps,
    scatter,
    owner,
    members,
    moreMembers,
    stats,
    list,
    footnote,
    width = WIDTH,
  } = props;
  const look = looks[tone];
  const ink = look.isDark ? 'var(--area-orgeat)' : 'var(--area-cassis)';
  const heading: ReactNode = (
    <div className="min-w-0">
      <p
        className={`${poster} leading-[1.02] ${scatter ? 'line-clamp-3' : 'line-clamp-2'}`}
        style={{ fontSize: titleSize(props) }}
      >
        {title}
      </p>
      {subline !== undefined && (
        <p
          className={`mt-[14px] text-[32px] leading-[1.2] font-semibold ${look.isDark ? 'text-litchi' : ''}`}
        >
          {subline}
        </p>
      )}
      {description !== undefined && (
        <p
          className={`mt-[18px] leading-[1.3] font-medium ${descriptionStyle(props)} ${look.isDark ? 'opacity-75' : ''}`}
        >
          {description}
        </p>
      )}
    </div>
  );

  return (
    <div
      role="img"
      aria-label={`${kindLabel}${separator} ${title}`}
      className="relative max-w-full overflow-hidden"
      style={{ width, height: (width * HEIGHT) / WIDTH }}
    >
      <div
        className="absolute top-0 left-0 h-[630px] w-[1200px] origin-top-left overflow-hidden bg-(--og-ground) font-web text-(--og-ink) [--area-ink:var(--og-ink)]"
        style={{
          transform: `scale(${width / WIDTH})`,
          ['--og-ground' as string]: look.ground,
          ['--og-ink' as string]: ink,
        }}
      >
        {!scatter &&
          blobs[look.blobs].map((blob) => (
            <span key={blob} className={`absolute rounded-full ${blob}`} />
          ))}
        {scatter?.slice(0, spots.length).map((drop, i) => (
          <span
            key={drop.id}
            className="absolute"
            style={{ left: spots[i]?.[0], top: spots[i]?.[1] }}
          >
            <Drop drop={drop} size={64} className="shadow-[0_9px_0_rgb(37_6_15/0.25)]" />
          </span>
        ))}
        <div className="relative flex h-full flex-col px-[64px] pt-[56px] pb-[52px]">
          <div className="flex items-center justify-between gap-[24px] text-[26px] leading-none font-semibold">
            <span className="*:h-[40px]">
              <Logo />
            </span>
            <span className="opacity-80">{kindLabel}</span>
          </div>
          {isLocked && (
            <span className="mt-[60px] inline-flex size-[92px] shrink-0 items-center justify-center rounded-full bg-off text-off-ink *:size-[40px]">
              <Icon icon={Lock} />
            </span>
          )}
          {pills && (
            <div className="mt-[40px] flex gap-[12px]">
              {pills.map((item) => (
                <span key={item.id} className={pill}>
                  <Icon icon={item.icon} />
                  {item.label}
                </span>
              ))}
            </div>
          )}
          <div
            className={`flex ${list ? 'min-h-0 flex-1 items-end gap-[48px]' : 'shrink-0 items-center gap-[44px]'} ${topSpace(props)} ${scatter ? 'max-w-[560px]' : titleSize(props) === 118 ? 'max-w-[980px]' : list || portrait ? '' : 'max-w-[1000px]'}`}
          >
            {portrait && (
              <Person
                person={portrait}
                className="size-[220px] text-[84px] shadow-[0_0_0_10px_var(--area-mandarine)]"
              />
            )}
            {list ? (
              <>
                <div className="flex h-full min-w-0 flex-1 flex-col justify-between gap-[20px]">
                  {heading}
                  {owner && <Owner owner={owner} />}
                </div>
                <ul className="w-[520px] shrink-0">
                  {list.map((area) => (
                    <li
                      key={area.id}
                      className="flex items-center justify-between gap-[18px] border-t-2 border-[rgb(37_6_15/0.14)] py-[12px]"
                    >
                      <span className="truncate text-[28px] leading-[1.1] font-bold">
                        {area.name}
                      </span>
                      <span className="flex">
                        {area.chain.map((drop) => (
                          <Drop
                            key={drop.id}
                            drop={drop}
                            size={20}
                            className="-ml-[8px] shadow-[0_0_0_4px_var(--og-ground)]"
                          />
                        ))}
                      </span>
                    </li>
                  ))}
                </ul>
              </>
            ) : (
              heading
            )}
          </div>
          {chain && isChainAbove && !list && (
            <div className="mt-[30px]">
              <Chain
                drops={chain}
                size={44}
                {...(moreSteps !== undefined && { more: moreSteps })}
              />
            </div>
          )}
          {!list && (
            <div className="mt-auto flex items-center gap-[20px]">
              {chain && !isChainAbove && (
                <div className={portrait ? 'pl-[4px]' : 'ml-[8px]'}>
                  <Chain
                    drops={chain}
                    size={portrait ? 34 : 40}
                    isFlat={portrait !== undefined}
                    {...(moreSteps !== undefined && { more: moreSteps })}
                  />
                </div>
              )}
              {members && (
                <div className="flex items-center">
                  {members.map((member) => (
                    <Person
                      key={member.id}
                      person={member}
                      className="-mr-[12px] size-[64px] text-[24px] shadow-[0_0_0_5px_var(--og-ground)]"
                    />
                  ))}
                  {moreMembers !== undefined && (
                    <span className="ml-[28px] text-[26px] font-bold">{moreMembers}</span>
                  )}
                </div>
              )}
              {owner && (
                <div className={chain && !isChainAbove ? 'ml-[28px] min-w-0' : 'min-w-0'}>
                  <Owner owner={owner} />
                </div>
              )}
              {footnote && (
                <span className={pill}>
                  <Icon icon={footnote.icon} />
                  {footnote.label}
                </span>
              )}
              {/* After a chain and its owner, the figures follow them. */}
              {!(chain && !isChainAbove && owner) && <span className="flex-1" />}
              {stats?.map((stat) => (
                <div
                  key={stat.id}
                  className={`flex flex-col items-end gap-[2px] ${portrait ? '[&+&]:ml-[40px]' : ''}`}
                >
                  <b className="font-poster text-[64px] leading-[0.9] font-black [font-stretch:70%]">
                    {stat.value}
                  </b>
                  <span className="text-[20px] leading-[1.2] font-semibold opacity-75">
                    {stat.label}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function Owner({ owner }: { owner: NonNullable<OgCardProps['owner']> }) {
  return (
    <div className="flex min-w-0 items-center gap-[16px]">
      {/* A dark avatar takes the colour of the card for its initials. */}
      <Person
        person={owner}
        className={`size-[72px] text-[28px] shadow-[0_0_0_5px_currentColor] ${owner.color === 'cassis' ? '[--tone-ink:var(--og-ground)]' : ''}`}
      />
      <div className="min-w-0">
        <p className="truncate text-[30px] leading-[1.15] font-bold">{owner.name}</p>
        <p className="text-[24px] leading-[1.2] font-medium opacity-70">{owner.detail}</p>
      </div>
    </div>
  );
}
