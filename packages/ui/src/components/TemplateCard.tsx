import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { type Tone, tones } from './tones';

/** Props of {@link TemplateCard}. */
export interface TemplateCardProps {
  name: string;
  /** Where the template is shown. */
  href?: string;
  /** Above the name, such as "Official template". */
  overline?: string;
  description?: string;
  /** A FlowChain. */
  chain: ReactNode;
  /** StatusBadges, such as who verified it. */
  badges?: ReactNode;
  /** The syrup of the template. Muted without it, when it cannot be installed. */
  tone?: Tone;
  /** Level of the name, 3 by default. */
  level?: 2 | 3;
  /** "lg" shows the one model the page is about, as beside its installation. */
  size?: 'md' | 'lg';
}

/** A ready made AREA of the store, as a poster. */
export function TemplateCard({
  name,
  href,
  overline,
  description,
  chain,
  badges,
  tone,
  level = 3,
  size = 'md',
}: TemplateCardProps) {
  const Tag = `h${level}` as const;
  const colour = tone
    ? `${tones[tone]} bg-(--tone) text-(--tone-ink) [&_:focus-visible]:outline-(--tone-ink)`
    : 'bg-s2 text-ink-2';
  return (
    <article
      {...(tone && { 'data-area-block': '' })}
      className={`${colour} relative flex min-w-0 flex-col items-start gap-3 rounded-[34px] p-5 ${
        href === undefined
          ? ''
          : 'motion-safe:transition-transform motion-safe:duration-enter motion-safe:ease-ressort motion-safe:hover:-translate-y-[3px]'
      }`}
    >
      {overline !== undefined && <p className="type-label font-bold">{overline}</p>}
      <Tag
        className={`poster-card [overflow-wrap:anywhere] ${size === 'lg' ? 'text-[2.9rem]' : ''}`}
      >
        {href === undefined ? (
          name
        ) : (
          <Link
            href={href}
            className="cursor-pointer text-inherit no-underline after:absolute after:inset-0 after:rounded-[34px]"
          >
            {name}
          </Link>
        )}
      </Tag>
      {description !== undefined && <p className="type-body font-medium">{description}</p>}
      <div className="mt-auto">{chain}</div>
      {badges !== undefined && <div className="flex flex-wrap gap-2">{badges}</div>}
    </article>
  );
}
