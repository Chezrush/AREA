import { CircleAlert, Info, TriangleAlert, Wrench, X } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const notice = tv({
  base: 'flex items-start gap-3 rounded-card p-4 text-ink',
  variants: {
    kind: {
      info: 'bg-s2',
      warning: 'bg-warning-soft',
      danger: 'bg-danger-soft',
      maintenance: 'bg-accent-soft text-on-accent-soft',
    },
  },
});

const glyphs = { info: Info, warning: TriangleAlert, danger: CircleAlert, maintenance: Wrench };

/** Props of {@link Notice}. */
export type NoticeProps = {
  title: string;
  body?: string;
  kind?: keyof typeof glyphs;
  action?: ReactNode;
} & ({ onDismiss?: never; dismissLabel?: never } | { onDismiss: () => void; dismissLabel: string });

/** A message about the state of a page or of the product. */
export function Notice({
  title,
  body,
  kind = 'info',
  action,
  onDismiss,
  dismissLabel,
}: NoticeProps) {
  return (
    <div role={kind === 'danger' ? 'alert' : 'status'} className={notice({ kind })}>
      <Icon icon={glyphs[kind]} />
      <div className="flex min-w-0 flex-1 flex-col items-start gap-1">
        <p className="type-body-strong">{title}</p>
        {body !== undefined && <p className="type-label">{body}</p>}
        {action}
      </div>
      {onDismiss && (
        <Button
          aria-label={dismissLabel}
          onPress={onDismiss}
          className="-m-2 inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full pressed:scale-95"
        >
          <Icon icon={X} size="sm" />
        </Button>
      )}
    </div>
  );
}
