import { Plus } from 'lucide-react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

/** The liquid neck that joins two steps, drawn on 140 by 56. */
const NECK = 'M0 0C30 0 43 10 43 28S30 56 0 56H140C110 56 97 46 97 28S110 0 140 0Z';
/** The drip that hangs under the last step, drawn on 140 by 40. */
const DRIP = 'M24 0C52 0 58 10 60 26C61 42 79 42 80 26C82 10 88 0 116 0Z';

const neck = tv({
  base: 'pointer-events-none absolute left-[calc(50%-70px)] w-[140px]',
  variants: {
    color: { surface: 'fill-s1', trigger: 'fill-mandarine', done: 'fill-pistache' },
  },
});

/** Props of {@link StepConnector}. */
export type StepConnectorProps = {
  /** The branch of a condition it starts, such as "yes" or "otherwise". */
  branch?: string;
  /** The run is going through it. */
  isLive?: boolean;
  /** The run went through it. */
  isDone?: boolean;
  /** It hangs under the trigger and takes its colour. */
  isFromTrigger?: boolean;
  /** A shorter neck, such as above the button that adds a step. */
  isShort?: boolean;
  /** The chain stops here: a drip and this word, such as "End". */
  endLabel?: string;
} & (
  | { onInsert?: never; insertLabel?: never }
  | {
      /** Adds a button that inserts a step here. */
      onInsert: () => void;
      insertLabel: string;
    }
);

/**
 * What joins two steps of a chain, so that they read as one material. Put it right between them,
 * without any gap.
 */
export function StepConnector({
  branch,
  isLive = false,
  isDone = false,
  isFromTrigger = false,
  isShort = false,
  endLabel,
  onInsert,
  insertLabel,
}: StepConnectorProps) {
  const color = isDone || isLive ? 'done' : isFromTrigger ? 'trigger' : 'surface';
  const isEnd = endLabel !== undefined;
  const height = isEnd
    ? 'h-[40px]'
    : isShort
      ? 'h-[28px]'
      : branch === undefined
        ? 'h-[56px]'
        : 'h-[84px]';
  return (
    <div className="flex w-full flex-col items-center">
      <div className={`relative z-[2] flex w-full flex-col items-center justify-center ${height}`}>
        <svg
          aria-hidden="true"
          viewBox={isEnd ? '0 0 140 40' : '0 0 140 56'}
          preserveAspectRatio="none"
          className={`${neck({ color })} ${isEnd ? '-top-px h-[41px] origin-top motion-safe:animate-goutter' : '-top-px h-[calc(100%+2px)] motion-safe:animate-etire'}`}
        >
          <path d={isEnd ? DRIP : NECK} />
        </svg>
        {branch !== undefined && (
          <span className="relative rounded-full bg-ink px-4 pt-2 pb-[9px] font-poster text-[1.35rem] leading-none font-black text-ground [font-stretch:70%]">
            {branch}
          </span>
        )}
        {isLive && !onInsert && branch === undefined && (
          <span
            aria-hidden="true"
            className="absolute top-0 size-[14px] rounded-full bg-cassis motion-safe:animate-relay motion-reduce:top-[calc(50%-7px)]"
          />
        )}
        {onInsert && (
          <Button
            aria-label={insertLabel}
            onPress={onInsert}
            className={`relative inline-flex size-target cursor-pointer items-center justify-center rounded-full text-ink before:absolute before:inset-[7px] before:rounded-full before:bg-ground before:transition-transform before:duration-state before:ease-ressort-vif hover:text-cassis motion-safe:hover:before:scale-125 hover:before:bg-pistache motion-safe:pressed:before:scale-75 ${color === 'surface' ? '' : 'focus-visible:outline-cassis'}`}
          >
            <span className="relative flex">
              <Icon icon={Plus} size="sm" />
            </span>
          </Button>
        )}
      </div>
      {isEnd && <span className="pt-2 type-caption text-ink-2">{endLabel}</span>}
    </div>
  );
}
