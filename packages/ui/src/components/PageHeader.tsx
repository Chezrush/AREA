import { ArrowLeft } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { Icon } from './Icon';
import { PosterTitle, type PosterTitleProps } from './PosterTitle';

/** Props of {@link PageHeader}. */
export interface PageHeaderProps {
  title: string;
  /** The page this one comes from. */
  back?: { href: string; label: string };
  /** Before the text, such as the Avatar of a team. */
  leading?: ReactNode;
  /** A word above the title, such as "Team". */
  overline?: string;
  /** What the page is for. */
  intro?: string;
  /** Under the title, such as badges or members. */
  meta?: ReactNode;
  /** Buttons, on the right of the title. */
  actions?: ReactNode;
  size?: PosterTitleProps['size'];
  /** Where the actions stand beside the title block: level with its end, or its middle. */
  actionsAlign?: 'end' | 'center';
}

/** The top of a page: its poster title, what it is about and what can be done. */
export function PageHeader({
  title,
  back,
  leading,
  overline,
  intro,
  meta,
  actions,
  size = 'hero',
  actionsAlign = 'end',
}: PageHeaderProps) {
  // Beside a giant title, the introduction is a statement of its own.
  const isAside = size === 'giant' && intro !== undefined;
  return (
    <header className="flex flex-col items-start gap-4 text-ink">
      {back && (
        <Link
          href={back.href}
          className="inline-flex min-h-target items-center gap-[6px] type-label underline decoration-edge underline-offset-4"
        >
          <Icon icon={ArrowLeft} size="sm" />
          {back.label}
        </Link>
      )}
      <div
        className={`flex w-full flex-wrap justify-between gap-5 ${actionsAlign === 'center' ? 'items-center' : 'items-end'}`}
      >
        <div
          className={`flex min-w-0 flex-wrap items-center gap-x-5 gap-y-4 ${isAside ? '' : 'flex-[1_1_320px]'}`}
        >
          {leading}
          <div className={`min-w-0 ${isAside ? '' : 'flex-[1_1_280px]'}`}>
            {overline !== undefined && (
              <p className="type-label font-bold text-ink-2">{overline}</p>
            )}
            <PosterTitle size={size}>{title}</PosterTitle>
            {intro !== undefined && !isAside && (
              <p className="type-body mt-[14px] max-w-[62ch] font-medium text-ink-2">{intro}</p>
            )}
            {meta !== undefined && (
              <div className="mt-2 flex flex-wrap items-center gap-3 type-label text-ink-2">
                {meta}
              </div>
            )}
          </div>
        </div>
        {isAside && (
          <p className="max-w-[46ch] flex-[1_1_340px] text-[1.25rem] leading-[1.4] font-semibold tracking-[-0.02em]">
            {intro}
          </p>
        )}
        {actions !== undefined && (
          <div className="flex flex-wrap items-center gap-3">{actions}</div>
        )}
      </div>
    </header>
  );
}
