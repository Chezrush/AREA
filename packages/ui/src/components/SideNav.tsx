import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button, Dialog, DialogTrigger, Link, Popover } from 'react-aria-components';
import { Avatar } from './Avatar';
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

/** The signed in person, at the bottom of a {@link SideNav}. */
export type NavAccount = {
  name: string;
  /** Under the name, such as an e-mail address. */
  detail?: string;
  initials: string;
  src?: string;
} & (
  | {
      href: string;
      /** The page shown is the account's own, such as the profile. */
      isCurrent?: boolean;
      panel?: never;
    }
  | {
      /** Opens this panel instead of a page, such as for the language and signing out. */
      panel: (close: () => void) => ReactNode;
      href?: never;
      isCurrent?: never;
    }
);

/** Props of {@link SideNav}. */
export interface SideNavProps {
  /** Names the navigation. */
  label: string;
  items: readonly NavItem[];
  /** Id of the page shown. */
  current?: string;
  /** The page shown is inside `current`, such as a record of its list, and not that page itself. */
  isInside?: boolean;
  /** Above the links, such as the Logo. On the left of the top bar under 768 px. */
  header?: ReactNode;
  /** Under the header, such as a SpaceSwitcher with `isAdaptive`. */
  switcher?: ReactNode;
  /** Links apart from the main ones, such as the settings: at the bottom, or in the top bar. */
  secondaryItems?: readonly NavItem[];
  account?: NavAccount;
}

// The full column from 1100 px, the rail from 768 to 1099 px.
const link = [
  'relative flex min-h-[50px] min-w-target cursor-pointer items-center gap-3 rounded-full px-[18px]',
  'font-web text-[1rem] leading-[1.35] font-semibold no-underline',
  'transition-[transform,scale,background-color,color] duration-state motion-safe:pressed:scale-[0.955]',
  'md:max-[1099px]:min-h-[62px] md:max-[1099px]:flex-col md:max-[1099px]:justify-center md:max-[1099px]:gap-[5px]',
  'md:max-[1099px]:rounded-[20px] md:max-[1099px]:px-[2px] md:max-[1099px]:py-2',
  'md:max-[1099px]:text-center md:max-[1099px]:text-[0.6875rem] md:max-[1099px]:leading-[1.1]',
].join(' ');

// The dock under 768 px.
const docked = [
  'max-md:min-h-[56px] max-md:flex-col max-md:justify-center max-md:gap-[3px] max-md:rounded-[24px]',
  'max-md:px-[2px] max-md:py-[6px] max-md:text-center max-md:text-[0.6875rem] max-md:leading-none',
].join(' ');

const state = (isCurrent: boolean) =>
  isCurrent ? 'bg-mandarine text-cassis' : 'text-ink-2 hover:bg-s2 hover:text-ink';

function NavLink({ item, current, isInside, isDocked }: LinkProps) {
  return (
    <Link
      href={item.href}
      {...(item.id === current && { 'aria-current': isInside ? 'true' : 'page' })}
      className={[
        link,
        isDocked ? docked : 'max-md:justify-center max-md:px-3',
        state(item.id === current),
      ].join(' ')}
    >
      <Icon icon={item.icon} />
      <span
        className={`min-w-0 flex-1 [overflow-wrap:anywhere] md:max-[1099px]:flex-none ${isDocked ? 'max-md:flex-none max-md:tracking-[-0.02em] max-md:whitespace-nowrap' : 'max-md:sr-only'}`}
      >
        {item.label}
      </span>
      {item.count !== undefined && (
        <span className="flex md:max-[1099px]:absolute md:max-[1099px]:top-1 md:max-[1099px]:right-[10px] md:max-[1099px]:scale-[0.85] max-md:absolute max-md:top-[3px] max-md:right-[calc(50%_-_22px)] max-md:scale-[0.8]">
          <Count value={item.count} />
        </span>
      )}
    </Link>
  );
}

interface LinkProps {
  item: NavItem;
  current: string | undefined;
  isInside: boolean;
  /** Part of the dock on a phone, not of the top bar. */
  isDocked: boolean;
}

const accountBox =
  'flex min-h-target min-w-target cursor-pointer items-center gap-3 rounded-full px-[10px] py-1 text-left text-ink-2 no-underline hover:bg-s2 current:bg-accent current:text-on-accent md:max-[1099px]:justify-center md:max-[1099px]:px-0 max-md:justify-center max-md:px-0';

function Account({ account }: { account: NavAccount }) {
  const content = (
    <>
      <Avatar
        initials={account.initials}
        color="ink"
        size="sm"
        {...(account.src !== undefined && { src: account.src })}
      />
      <span className="flex min-w-0 flex-col md:max-[1099px]:sr-only max-md:sr-only">
        <span className="type-label [overflow-wrap:anywhere]">{account.name}</span>
        {account.detail !== undefined && (
          <span className="type-caption [overflow-wrap:anywhere]">{account.detail}</span>
        )}
      </span>
    </>
  );
  if (account.panel) {
    return (
      <DialogTrigger>
        <Button className={accountBox}>{content}</Button>
        <Popover
          placement="top start"
          className="max-w-sm overflow-auto rounded-[26px] border border-line bg-surface text-ink shadow-float motion-safe:animate-eclot motion-safe:[animation-timing-function:var(--area-m-ressort-vif)]!"
        >
          <Dialog aria-label={account.name} className="p-4 outline-none">
            {({ close }) => account.panel(close)}
          </Dialog>
        </Popover>
      </DialogTrigger>
    );
  }
  return (
    <Link
      href={account.href}
      {...(account.isCurrent && { 'aria-current': 'page' as const })}
      className={accountBox}
    >
      {content}
    </Link>
  );
}

/**
 * The main navigation: a full height column, a rail of icons from 768 to 1099 px, and under 768 px a
 * top bar with a floating dock at the bottom of the screen.
 */
export function SideNav({
  label,
  items,
  current,
  isInside = false,
  header,
  switcher,
  secondaryItems = [],
  account,
}: SideNavProps) {
  return (
    <div
      className={[
        'flex shrink-0 flex-col gap-[28px] px-4 pt-[28px] pb-[20px] text-ink',
        'md:sticky md:top-0 md:h-dvh md:w-[264px] md:overflow-y-auto',
        'md:max-[1099px]:w-[96px] md:max-[1099px]:gap-5 md:max-[1099px]:px-2 md:max-[1099px]:pt-[22px]',
        'max-md:sticky max-md:top-0 max-md:isolate max-md:z-30 max-md:w-full max-md:flex-row max-md:items-center',
        'max-md:justify-between max-md:gap-2 max-md:py-2 max-md:pr-3 max-md:pl-4',
        // The blur is on a pseudo element: on the bar itself it would hold the dock inside it.
        'max-md:before:absolute max-md:before:inset-0 max-md:before:-z-10 max-md:before:bg-ground/85',
        'max-md:before:backdrop-blur-bar',
        // On a very low window, such as at 400 % zoom, fixed bars would leave no room for the page.
        '[@media(max-height:30rem)]:max-md:relative [@media(max-height:30rem)]:max-md:flex-wrap',
      ].join(' ')}
    >
      {header !== undefined && (
        <div className="flex min-h-target items-center px-[14px] md:max-[1099px]:justify-center md:max-[1099px]:px-0 md:max-[1099px]:[&>*]:scale-[0.78] max-md:px-0">
          {header}
        </div>
      )}
      {switcher !== undefined && <div className="flex min-w-0 justify-center">{switcher}</div>}
      <nav
        aria-label={label}
        className={[
          'flex-1',
          'max-md:fixed max-md:right-3 max-md:bottom-[max(12px,env(safe-area-inset-bottom))] max-md:left-3 max-md:z-30',
          'max-md:rounded-[30px] max-md:bg-surface/80 max-md:p-[6px] max-md:shadow-float max-md:backdrop-blur-bar',
          'max-md:border max-md:border-line motion-safe:max-md:animate-monte',
          '[@media(prefers-reduced-transparency:reduce)]:max-md:bg-surface',
          '[@media(max-height:30rem)]:max-md:static [@media(max-height:30rem)]:max-md:order-last [@media(max-height:30rem)]:max-md:basis-full',
        ].join(' ')}
      >
        <ul className="flex flex-col gap-1 max-md:grid max-md:auto-cols-fr max-md:grid-flow-col max-md:gap-[2px]">
          {items.map((item) => (
            <li key={item.id} className="min-w-0">
              <NavLink item={item} current={current} isInside={isInside} isDocked />
            </li>
          ))}
        </ul>
      </nav>
      {(secondaryItems.length > 0 || account) && (
        <div className="flex flex-col gap-1 max-md:ml-auto max-md:flex-row max-md:items-center">
          {secondaryItems.length > 0 && (
            <ul className="flex flex-col gap-1 max-md:flex-row">
              {secondaryItems.map((item) => (
                <li key={item.id}>
                  <NavLink item={item} current={current} isInside={isInside} isDocked={false} />
                </li>
              ))}
            </ul>
          )}
          {account && <Account account={account} />}
        </div>
      )}
    </div>
  );
}
