import { Bookmark } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';

/** One view of a list: a set of filters with its own address. */
export interface SavedView {
  id: string;
  label: string;
  href: string;
  /** Already written, such as "18 240". */
  count?: string;
  /** Saved by someone of the team, not built in. */
  isSaved?: boolean;
}

/** Props of {@link SavedViews}. */
export interface SavedViewsProps {
  /** Names the navigation. */
  label: string;
  views: readonly SavedView[];
  current?: string;
  /** ToolButtons, such as "Save the view". */
  actions?: ReactNode;
}

/** The ready made filters of a list, one link each. */
export function SavedViews({ label, views, current, actions }: SavedViewsProps) {
  return (
    <div className="flex flex-wrap items-center gap-[6px] text-ink">
      <nav aria-label={label} className="contents">
        <ul className="flex flex-wrap items-center gap-[6px] p-[6px] -m-[6px] sm:contents max-sm:w-[calc(100%_+_12px)] max-sm:flex-nowrap max-sm:overflow-x-auto max-sm:[scrollbar-width:none]">
          {views.map((view) => (
            <li key={view.id} className="shrink-0">
              <Link
                href={view.href}
                {...(view.id === current && { 'aria-current': 'true' })}
                className={`inline-flex min-h-target cursor-pointer items-center gap-2 rounded-full border-2 px-3 font-web text-[0.9375rem] leading-none font-semibold whitespace-nowrap no-underline ${press} ${
                  view.id === current ? 'border-ink bg-s2' : 'border-transparent hover:bg-s1'
                }`}
              >
                {view.isSaved && <Icon icon={Bookmark} size="sm" />}
                {view.label}
                {view.count !== undefined && (
                  <span className="font-medium text-ink-2 tabular-nums">{view.count}</span>
                )}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      {actions !== undefined && (
        <div className="ml-auto flex flex-wrap gap-1 max-sm:ml-0 max-sm:w-full">{actions}</div>
      )}
    </div>
  );
}
