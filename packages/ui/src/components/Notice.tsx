import { CircleAlert, Info, type LucideIcon, TriangleAlert, Wrench, X } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const notice = tv({
  slots: {
    root: 'grid grid-cols-[24px_minmax(0,1fr)_auto] items-center gap-x-[14px] gap-y-1 rounded-card px-[20px] py-[18px] text-ink',
    glyph: 'flex self-start pt-[2px]',
  },
  variants: {
    kind: {
      // What is about to happen, said without a warning.
      plain: { root: 'grid-cols-[minmax(0,1fr)_auto] bg-s2' },
      info: { root: 'bg-s2' },
      warning: { root: 'bg-warning-soft', glyph: 'text-warning' },
      danger: { root: 'bg-danger-soft', glyph: 'text-danger' },
      maintenance: { root: 'bg-accent-soft text-on-accent-soft' },
    },
  },
});

const glyphs = {
  plain: null,
  info: Info,
  warning: TriangleAlert,
  danger: CircleAlert,
  maintenance: Wrench,
};

/** Props of {@link Notice}. */
export type NoticeProps = {
  title: string;
  /** Running text, which may hold a Code or a Link. */
  body?: ReactNode;
  kind?: keyof typeof glyphs;
  action?: ReactNode;
  /** Instead of the icon of the kind, such as a crossed antenna for a lost connection. */
  icon?: LucideIcon;
} & ({ onDismiss?: never; dismissLabel?: never } | { onDismiss: () => void; dismissLabel: string });

/** A message about the state of a page or of the product. */
export function Notice({
  title,
  body,
  kind = 'info',
  action,
  icon,
  onDismiss,
  dismissLabel,
}: NoticeProps) {
  const { root, glyph } = notice({ kind });
  const drawn = icon ?? glyphs[kind];
  return (
    <div
      role={kind === 'danger' ? 'alert' : 'status'}
      className={root(
        icon && kind === 'plain' ? { class: 'grid-cols-[24px_minmax(0,1fr)_auto]' } : {},
      )}
    >
      {drawn && (
        <span className={glyph()}>
          <Icon icon={drawn} />
        </span>
      )}
      <div className="flex min-w-0 flex-col items-start gap-[2px]">
        <p className="type-body-strong">{title}</p>
        {body !== undefined && <p className="type-body">{body}</p>}
      </div>
      {(action !== undefined || onDismiss) && (
        <div
          className={`flex items-center gap-3 ${action === undefined ? '' : 'max-sm:col-start-2 max-sm:mt-2 max-sm:flex-wrap'}`}
        >
          {action}
          {onDismiss && (
            <Button
              aria-label={dismissLabel}
              onPress={onDismiss}
              className="-m-2 inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full motion-safe:pressed:scale-95"
            >
              <Icon icon={X} size="sm" />
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
