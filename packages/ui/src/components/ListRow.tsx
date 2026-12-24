import { ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button, Link } from 'react-aria-components';
import { Icon } from './Icon';

/** A list of {@link ListRow}. */
export function List({
  children,
  label,
  isBare = false,
}: {
  children: ReactNode;
  label?: string;
  /** No surface of its own and a line between rows: the list of a Card or a Panel. */
  isBare?: boolean;
}) {
  return (
    <ul
      {...(label !== undefined && { 'aria-label': label })}
      className={`flex flex-col ${
        isBare
          ? 'divide-y divide-line *:min-h-[62px] *:gap-4 *:rounded-none *:px-0 *:py-2'
          : 'rounded-[34px] bg-s1 p-[6px]'
      }`}
    >
      {children}
    </ul>
  );
}

/** Props of {@link ListRow}. */
export interface ListRowProps {
  /** Text, or a Highlight of it. */
  title: ReactNode;
  subtitle?: ReactNode;
  /** Before the text, such as an Avatar or a ServiceDrop. */
  leading?: ReactNode;
  /** After the text, such as a Switch. A control here keeps its own press. */
  trailing?: ReactNode;
  /** Where the row leads. */
  href?: string;
  /** Makes the row a choice made in place, when it leads to no other page. */
  onPress?: () => void;
}

/** One line of a List. */
export function ListRow({ title, subtitle, leading, trailing, href, onPress }: ListRowProps) {
  const isPressable = href !== undefined || onPress !== undefined;
  const text = (
    <>
      <span className="type-body-strong">{title}</span>
      {subtitle !== undefined && <span className="type-label text-ink-2">{subtitle}</span>}
    </>
  );
  // Under its basis, the text keeps the line and what trails it goes below.
  const column = 'flex min-h-target min-w-0 flex-[1_1_130px] flex-col justify-center';
  const cover = `${column} cursor-pointer rounded-field no-underline after:absolute after:inset-0 after:rounded-[26px]`;
  return (
    <li
      className={`relative flex min-h-[76px] flex-wrap items-center gap-x-[22px] gap-y-2 rounded-[26px] px-[22px] py-4 text-ink motion-safe:animate-monte motion-safe:[&:nth-child(2)]:[animation-delay:60ms]! motion-safe:[&:nth-child(3)]:[animation-delay:100ms]! motion-safe:[&:nth-child(4)]:[animation-delay:140ms]! motion-safe:[&:nth-child(n+5)]:[animation-delay:180ms]! ${
        isPressable ? 'hover:bg-s2' : ''
      }`}
    >
      {leading}
      {href !== undefined ? (
        // The link covers the whole row; a control of `trailing` sits above it.
        <Link href={href} className={cover}>
          {text}
        </Link>
      ) : onPress ? (
        <Button onPress={onPress} className={`${cover} text-left`}>
          {text}
        </Button>
      ) : (
        <div className={column}>{text}</div>
      )}
      {(trailing !== undefined || isPressable) && (
        // Together, so that the chevron never wraps on its own.
        <span className="ml-auto flex items-center gap-[22px]">
          {trailing !== undefined && (
            <span className="flex [&_:is(a,button,label)]:relative [&_:is(a,button,label)]:z-[1]">
              {trailing}
            </span>
          )}
          {isPressable && (
            <span className="text-ink-2">
              <Icon icon={ChevronRight} />
            </span>
          )}
        </span>
      )}
    </li>
  );
}
