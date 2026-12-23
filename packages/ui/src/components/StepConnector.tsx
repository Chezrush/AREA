import { Plus } from 'lucide-react';
import { Button } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link StepConnector}. */
export type StepConnectorProps = {
  /** The branch of a condition it starts, such as "yes" or "otherwise". */
  branch?: string;
  isLive?: boolean;
} & (
  | { onInsert?: never; insertLabel?: never }
  | {
      /** Adds a button that inserts a step here. */
      onInsert: () => void;
      insertLabel: string;
    }
);

/** The vertical line between two steps of the builder. */
export function StepConnector({
  branch,
  isLive = false,
  onInsert,
  insertLabel,
}: StepConnectorProps) {
  return (
    <div className="relative flex min-h-8 flex-col items-center justify-center gap-1">
      <span
        aria-hidden="true"
        className={`absolute inset-y-0 left-[calc(50%-1px)] w-[2px] ${
          isLive ? 'animate-pulse bg-accent motion-reduce:animate-none' : 'bg-line'
        }`}
      />
      {branch !== undefined && (
        <span className="relative rounded-full bg-ink px-4 py-1 type-label text-ground">
          {branch}
        </span>
      )}
      {onInsert && (
        <Button
          aria-label={insertLabel}
          onPress={onInsert}
          className="relative inline-flex size-target cursor-pointer items-center justify-center rounded-full border border-edge bg-surface text-ink hover:border-accent hover:bg-accent hover:text-on-accent pressed:scale-95"
        >
          <Icon icon={Plus} />
        </Button>
      )}
    </div>
  );
}
