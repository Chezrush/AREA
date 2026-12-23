import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';

/** Props of {@link ServiceRow}. */
export interface ServiceRowProps {
  /** A ServiceDrop. */
  mark: ReactNode;
  name: string;
  detail?: string;
  /** A StatusBadge or a Button, after the name. */
  trailing?: ReactNode;
  /** Makes the name a choice. `trailing` stays outside it. */
  onPress?: () => void;
  isDisabled?: boolean;
}

/** One service, to choose or to manage. */
export function ServiceRow({
  mark,
  name,
  detail,
  trailing,
  onPress,
  isDisabled = false,
}: ServiceRowProps) {
  const content = (
    <>
      {mark}
      <span className="flex min-w-0 flex-col">
        <span className="type-body-strong">{name}</span>
        {detail !== undefined && <span className="type-caption text-ink-2">{detail}</span>}
      </span>
    </>
  );
  const main = 'flex min-h-8 min-w-0 flex-1 items-center gap-4 rounded-field px-4 text-left';
  return (
    <div className="flex items-center gap-3 text-ink">
      {onPress ? (
        <Button
          onPress={onPress}
          isDisabled={isDisabled}
          className={`${main} cursor-pointer hover:bg-s2 pressed:scale-[0.985] disabled:cursor-not-allowed disabled:opacity-55`}
        >
          {content}
        </Button>
      ) : (
        <div className={main}>{content}</div>
      )}
      {trailing}
    </div>
  );
}
