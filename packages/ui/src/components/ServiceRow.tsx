import { ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button, Link } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link ServiceRow}. */
export interface ServiceRowProps {
  /** A ServiceDrop. */
  mark: ReactNode;
  name: string;
  detail?: string;
  /** A StatusBadge or a Button, after the name. */
  trailing?: ReactNode;
  /** Makes the row a choice. A control in `trailing` keeps its own press. */
  onPress?: () => void;
  /** Makes the row a link, when the choice is another page. */
  href?: string;
  /** A framed row, as the way to the whole catalogue after the cards. */
  isOutlined?: boolean;
  isDisabled?: boolean;
}

/** One service, to choose or to manage. */
export function ServiceRow({
  mark,
  name,
  detail,
  trailing,
  onPress,
  href,
  isOutlined = false,
  isDisabled = false,
}: ServiceRowProps) {
  const content = (
    <>
      {mark}
      <span className="flex min-w-0 flex-col">
        <span className="text-[1.125rem] leading-snug font-bold tracking-[-0.014em]">{name}</span>
        {detail !== undefined && (
          <span className="type-label text-ink-2 [overflow-wrap:anywhere]">{detail}</span>
        )}
      </span>
    </>
  );
  const main =
    'flex min-h-[44px] min-w-0 flex-1 basis-[9rem] items-center gap-[14px] rounded-field text-left';
  const isPressable = (onPress !== undefined || href !== undefined) && !isDisabled;
  // The press area covers the whole row; a control of `trailing` sits above it.
  const press = `${main} cursor-pointer no-underline text-ink after:absolute after:inset-0 after:rounded-[inherit] disabled:cursor-not-allowed`;
  return (
    <div
      className={`relative flex min-h-[68px] flex-wrap items-center gap-[14px] text-ink transition-transform duration-press ${
        isOutlined ? 'rounded-[34px] border-2 border-line p-5' : 'rounded-[16px] px-4 py-3'
      } ${
        isPressable ? 'hover:bg-s2 motion-safe:has-[>[data-pressed]]:scale-[0.985]' : ''
      } ${isDisabled ? 'opacity-55' : ''}`}
    >
      {href !== undefined ? (
        <Link href={href} isDisabled={isDisabled} className={press}>
          {content}
        </Link>
      ) : onPress ? (
        <Button onPress={onPress} isDisabled={isDisabled} className={press}>
          {content}
        </Button>
      ) : (
        <div className={main}>{content}</div>
      )}
      {trailing !== undefined && (
        <span className="flex [&_:is(a,button,label)]:relative [&_:is(a,button,label)]:z-[1]">
          {trailing}
        </span>
      )}
      {(onPress !== undefined || href !== undefined) && (
        <span className="text-ink-2">
          <Icon icon={ChevronRight} />
        </span>
      )}
    </div>
  );
}
