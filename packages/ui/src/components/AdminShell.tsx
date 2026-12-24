import { ExternalLink, LogOut, type LucideIcon, Menu, Search, X } from 'lucide-react';
import { Fragment, type ReactNode, useEffect, useId, useState } from 'react';
import { Button, Link } from 'react-aria-components';
import { Avatar } from './Avatar';
import { BrandTag } from './BrandTag';
import { Count } from './Count';
import { EnvBadge, type Environment } from './EnvBadge';
import { Icon } from './Icon';
import { Kbd } from './Kbd';
import { press } from './press';

/** One page of the back-office. */
export interface AdminNavItem {
  id: string;
  label: string;
  icon: LucideIcon;
  href: string;
  count?: number;
  /** For a page outside the back-office, opened in a new tab: read after the label, such as "new tab". */
  newTabLabel?: string;
}

/** Pages under one heading. */
export interface AdminNavGroup {
  label: string;
  items: readonly AdminNavItem[];
  /** A link at the end of the heading, such as "Manage". */
  action?: { label: string; href: string };
  /** Further items under smaller headings, after the items. */
  sections?: readonly { label: string; items: readonly AdminNavItem[] }[];
}

/** Props of {@link AdminShell}. */
export interface AdminShellProps {
  environment: { env: Environment; label: string };
  /** Such as the Logo linked to the first page. */
  brand: ReactNode;
  /** Written beside the brand, such as "Admin". */
  brandTag: string;
  /** Names the navigation. */
  navLabel: string;
  groups: readonly AdminNavGroup[];
  /** Id of the page shown. */
  current?: string;
  /** Opens the command palette, on a press and on Cmd+K or Ctrl+K. */
  search: { label: string; shortcut?: string; onPress: () => void };
  /** A link that leaves the back-office, opened in a new tab. */
  externalLink?: { label: string; href: string; newTabLabel: string };
  account: {
    name: string;
    detail: string;
    initials: string;
    signOutLabel: string;
    onSignOut: () => void;
  };
  /** Names of the menu button on a narrow screen. */
  menuLabel: string;
  closeMenuLabel: string;
  /** Starts with the menu of a narrow screen open. */
  isMenuDefaultOpen?: boolean;
  /** The page. */
  children: ReactNode;
}

const iconButton = `inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-[12px] hover:bg-s2 ${press}`;

interface NavListProps {
  labelledBy: string;
  items: readonly AdminNavItem[];
  current: string | undefined;
  onFollow: () => void;
}

function NavList({ labelledBy, items, current, onFollow }: NavListProps) {
  return (
    <ul aria-labelledby={labelledBy} className="flex flex-col gap-[1px]">
      {items.map((item) => (
        <li key={item.id}>
          <Link
            href={item.href}
            onPress={onFollow}
            {...(item.newTabLabel !== undefined && { target: '_blank', rel: 'noreferrer' })}
            {...(item.id === current && { 'aria-current': 'page' })}
            className={`flex min-h-target cursor-pointer items-center gap-[11px] rounded-full px-3 font-web text-[0.9375rem] leading-[1.3] font-semibold no-underline ${press} ${
              item.id === current
                ? 'bg-mandarine text-cassis'
                : 'text-ink-2 hover:bg-s2 hover:text-ink'
            }`}
          >
            <Icon icon={item.icon} size="sm" />
            <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">{item.label}</span>
            {item.count !== undefined && <Count value={item.count} />}
            {item.newTabLabel !== undefined && (
              <>
                <Icon icon={ExternalLink} size="sm" />
                <span className="sr-only">{item.newTabLabel}</span>
              </>
            )}
          </Link>
        </li>
      ))}
    </ul>
  );
}

function useSearchShortcut(open: () => void) {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey)) return;
      if (event.altKey || event.shiftKey || event.defaultPrevented) return;
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest('[role="dialog"], [role="alertdialog"]')) return;
      // Also keeps the browser from taking the keys for its own search.
      event.preventDefault();
      open();
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [open]);
}

/**
 * The frame of every back-office page: a bar in the colour of the environment, the navigation on the
 * side and the page. Under 900 px the navigation is a menu behind a button. Cmd+K and Ctrl+K open the
 * search, except from inside a dialog.
 */
export function AdminShell({
  environment,
  brand,
  brandTag,
  navLabel,
  groups,
  current,
  search,
  externalLink,
  account,
  menuLabel,
  closeMenuLabel,
  isMenuDefaultOpen = false,
  children,
}: AdminShellProps) {
  const [isOpen, setOpen] = useState(isMenuDefaultOpen);
  const id = useId();
  const onPhone = isOpen ? '' : 'max-[899px]:hidden';
  const list = { current, onFollow: () => setOpen(false) };
  useSearchShortcut(search.onPress);

  return (
    <div className="relative flex min-h-dvh bg-ground text-ink max-[899px]:flex-col">
      <span
        aria-hidden="true"
        className={`absolute inset-x-0 top-0 z-40 h-[6px] ${environment.env === 'production' ? 'bg-grenadine' : 'bg-curacao'}`}
      />
      <div
        className={[
          'flex shrink-0 flex-col gap-4 px-4 pt-[26px] pb-4',
          'min-[900px]:sticky min-[900px]:top-0 min-[900px]:h-dvh min-[900px]:w-[264px]',
          'max-[899px]:sticky max-[899px]:top-0 max-[899px]:z-30 max-[899px]:bg-ground max-[899px]:px-3 max-[899px]:py-[10px]',
          isOpen ? 'max-[899px]:h-dvh' : '',
        ].join(' ')}
      >
        <div className="flex items-center justify-between gap-2 px-1">
          {/* The environment stands under the brand, not beside it. */}
          <div className="flex min-w-0 flex-1 flex-col items-start gap-[6px]">
            <div className="flex min-h-target items-center gap-[10px]">
              {/* A logo places itself at the start of its row: here it sits with the tag. */}
              <span className="flex *:self-center">{brand}</span>
              <BrandTag label={brandTag} />
            </div>
            <EnvBadge env={environment.env} label={environment.label} />
          </div>
          <div className="flex min-[900px]:hidden">
            <Button aria-label={search.label} onPress={search.onPress} className={iconButton}>
              <Icon icon={Search} />
            </Button>
            <Button
              aria-label={isOpen ? closeMenuLabel : menuLabel}
              aria-expanded={isOpen}
              aria-controls={id}
              onPress={() => setOpen(!isOpen)}
              className={iconButton}
            >
              <Icon icon={isOpen ? X : Menu} />
            </Button>
          </div>
        </div>
        <Button
          onPress={search.onPress}
          className={`flex min-h-target shrink-0 cursor-pointer items-center justify-between gap-2 rounded-[14px] bg-s1 px-3 type-label hover:bg-s2 max-[899px]:hidden ${press}`}
        >
          <span className="inline-flex items-center gap-2">
            <Icon icon={Search} size="sm" />
            {search.label}
          </span>
          {search.shortcut !== undefined && <Kbd>{search.shortcut}</Kbd>}
        </Button>
        <div id={id} className={`flex min-h-0 flex-1 flex-col gap-3 ${onPhone}`}>
          <nav
            aria-label={navLabel}
            className="-mx-2 flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-2 pb-[28px] [mask-image:linear-gradient(to_bottom,#000_calc(100%_-_28px),transparent)] [scrollbar-width:thin]"
          >
            {groups.map((group, index) => (
              <div key={group.label} className="flex flex-col gap-[1px]">
                <div className="flex items-center justify-between gap-2">
                  <p
                    id={`${id}-${index}`}
                    className="px-3 py-[6px] font-web text-[0.75rem] leading-none font-bold tracking-[0.06em] text-ink-2 uppercase"
                  >
                    {group.label}
                  </p>
                  {group.action && (
                    <Link
                      href={group.action.href}
                      onPress={list.onFollow}
                      className="inline-flex min-h-target items-center px-3 type-label underline underline-offset-4 hover:decoration-2"
                    >
                      {group.action.label}
                    </Link>
                  )}
                </div>
                <NavList labelledBy={`${id}-${index}`} items={group.items} {...list} />
                {group.sections?.map((section, position) => (
                  <Fragment key={section.label}>
                    <p
                      id={`${id}-${index}-${position}`}
                      className="px-3 pt-2 pb-[6px] font-web text-[0.75rem] leading-none font-semibold text-ink-2"
                    >
                      {section.label}
                    </p>
                    <NavList
                      labelledBy={`${id}-${index}-${position}`}
                      items={section.items}
                      {...list}
                    />
                  </Fragment>
                ))}
              </div>
            ))}
          </nav>
          <div className="flex flex-col gap-1 px-1">
            {externalLink && (
              <Link
                href={externalLink.href}
                target="_blank"
                rel="noreferrer"
                className="inline-flex min-h-target items-center gap-2 self-start px-2 type-label underline decoration-edge decoration-1 underline-offset-4 hover:decoration-current hover:decoration-2"
              >
                {externalLink.label}
                <Icon icon={ExternalLink} size="sm" />
                <span className="sr-only">{externalLink.newTabLabel}</span>
              </Link>
            )}
            <div className="flex items-center gap-3 px-1">
              <Avatar initials={account.initials} color="litchi" size="sm" />
              <p className="flex min-w-0 flex-1 flex-col [overflow-wrap:anywhere]">
                <span className="type-label">{account.name}</span>
                <span className="type-caption text-ink-2">{account.detail}</span>
              </p>
              <Button
                aria-label={account.signOutLabel}
                onPress={account.onSignOut}
                className={iconButton}
              >
                <Icon icon={LogOut} size="sm" />
              </Button>
            </div>
          </div>
        </div>
      </div>
      <main
        className={`flex min-w-0 flex-1 flex-col gap-[20px] sm:[&_h1]:[font-size:min(4.6rem,8vw)] px-4 pt-[18px] pb-[72px] min-[900px]:gap-[24px] min-[900px]:px-[clamp(20px,3vw,48px)] min-[900px]:pt-[36px] ${isOpen ? 'max-[899px]:hidden' : ''}`}
      >
        {children}
      </main>
    </div>
  );
}
