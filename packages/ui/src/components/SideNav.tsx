import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { Count } from './Count';
import { Icon } from './Icon';

/** One destination of a {@link SideNav}. */
export interface NavItem {
  id: string;
  label: string;
  icon: LucideIcon;
  href: string;
  count?: number;
}

/** Props of {@link SideNav}. */
export interface SideNavProps {
  /** Names the navigation. */
  label: string;
  items: readonly NavItem[];
  /** Id of the page shown. */
  current?: string;
  /** Above the links, such as the Logo. Hidden on small screens. */
  header?: ReactNode;
}

/** The main navigation: a column, a rail of icons from 768 to 1099 px, a row under 768 px. */
export function SideNav({ label, items, current, header }: SideNavProps) {
  return (
    <nav aria-label={label} className="flex flex-col gap-6 p-4 text-ink md:max-[1099px]:w-fit">
      {header !== undefined && <div className="max-md:hidden">{header}</div>}
      <ul className="flex gap-1 max-md:justify-around md:flex-col">
        {items.map((item) => (
          <li key={item.id}>
            <Link
              href={item.href}
              {...(item.id === current && { 'aria-current': 'page' })}
              className={[
                'flex min-h-target min-w-target items-center justify-center gap-3 rounded-field px-3 no-underline',
                'type-label hover:bg-s2 hover:text-ink min-[1100px]:justify-start',
                item.id === current ? 'bg-s2 text-ink' : 'text-ink-2',
              ].join(' ')}
            >
              <Icon icon={item.icon} />
              <span className="flex-1 md:max-[1099px]:sr-only">{item.label}</span>
              {item.count !== undefined && <Count value={item.count} />}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}
