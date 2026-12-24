import { type ReactNode, useId } from 'react';
import { Link } from 'react-aria-components';
import { press } from './press';
import { onSyrup, tones } from './tones';

/** Props of {@link Panel}. */
export type PanelProps = {
  title: string;
  /** Level of the title in the page. 2 by default. */
  level?: 2 | 3;
  /** "poster" is the roomier panel of the application, such as a settings page; "default" is the back-office one. */
  size?: 'default' | 'poster';
  children: ReactNode;
  /**
   * "danger" draws a red outline, such as around an incident or a destructive action. "grenadine"
   * fills the panel with that syrup, such as around a service that must be linked again.
   */
  tone?: 'default' | 'danger' | 'grenadine';
  /** A line above the title, such as StatusBadges and a date. */
  eyebrow?: ReactNode;
  /** Before the title and the content, such as a ServiceDrop. The actions then end the row. */
  leading?: ReactNode;
  /**
   * A line under the title, such as what is distributed. With `leading`, the content then takes
   * the whole width under that heading.
   */
  subtitle?: string;
  /** No surface: a titled part of the page whose content brings its own, such as a DataTable. */
  isBare?: boolean;
} & (
  | {
      /** Controls of the panel, at the end of its title line. */
      actions?: ReactNode;
      href?: never;
    }
  /** The whole panel is a link: it then holds no other control. */
  | { actions?: never; href: string }
);

const box = 'flex min-w-0 flex-col bg-s1 text-ink max-sm:px-[18px] max-sm:py-[20px]';

const sizes = {
  default: {
    box: 'rounded-[28px] px-[24px] py-[22px]',
    title: '[font-size:2.2rem]',
    gap: 'gap-[14px]',
  },
  poster: {
    box: 'rounded-[38px] p-[28px]',
    title: '[font-size:2.6rem] max-sm:[font-size:clamp(1.75rem,8.6vw,2.5rem)]',
    gap: 'gap-[18px]',
  },
};

/** A part of a page under its own title. */
export function Panel({
  title,
  level = 2,
  size = 'default',
  actions,
  href,
  tone = 'default',
  eyebrow,
  leading,
  subtitle,
  isBare = false,
  children,
}: PanelProps) {
  const id = useId();
  const Title = level === 2 ? 'h2' : 'h3';
  const outline = tone === 'danger' ? 'border-2 border-grenadine' : '';
  const sized = sizes[size];
  const filled = tone === 'grenadine' ? `${tones.grenadine} ${onSyrup}` : '';
  // On a syrup the background and the text are the ones of the syrup.
  const surface = `${filled ? box.replace('bg-s1 text-ink', filled) : box} ${sized.box} ${outline}`;
  const heading = (
    <Title id={id} className={`poster-section ${sized.title} [overflow-wrap:anywhere]`}>
      {title}
    </Title>
  );
  const top = eyebrow !== undefined && (
    <div className="flex flex-wrap items-center gap-2 type-label text-ink-2">{eyebrow}</div>
  );

  const below = subtitle !== undefined && <p className="type-label text-ink-2">{subtitle}</p>;

  let body: ReactNode;
  let gap = sized.gap;
  if (leading !== undefined && subtitle !== undefined) {
    body = (
      <>
        <div className="flex flex-wrap items-center gap-[14px]">
          {leading}
          <div className="min-w-0 flex-1">
            {top}
            {heading}
            {below}
          </div>
          {actions}
        </div>
        {children}
      </>
    );
  } else if (leading !== undefined) {
    gap = '';
    body = (
      <div className="flex flex-wrap items-center gap-4">
        {leading}
        <div className="min-w-0 flex-[1_1_300px] font-medium">
          {top}
          {heading}
          {children}
        </div>
        {actions}
      </div>
    );
  } else {
    body = (
      <>
        {top}
        <div className="flex flex-wrap items-end justify-between gap-3">
          {heading}
          {actions}
        </div>
        {below}
        {children}
      </>
    );
  }

  if (href !== undefined) {
    return (
      <Link
        href={href}
        aria-labelledby={id}
        className={`${surface} cursor-pointer gap-3 no-underline hover:bg-s2 motion-safe:hover:-translate-y-[3px] ${press}`}
      >
        {body}
      </Link>
    );
  }

  return (
    <section
      aria-labelledby={id}
      className={`${isBare ? 'flex min-w-0 flex-col text-ink' : surface} ${gap}`}
    >
      {body}
    </section>
  );
}
